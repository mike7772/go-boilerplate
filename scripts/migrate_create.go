//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/mike7772/go-boilerplate/internal/config"
	"github.com/mike7772/go-boilerplate/internal/models"
	"github.com/mike7772/go-boilerplate/internal/storage"
	"github.com/mike7772/go-boilerplate/pkg/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// allModels lists every GORM model to diff against the DB.
// Add new models here as you create them.
var allModels = []interface{}{
	&models.User{},
	&models.UserAuth{},
	&models.Session{},
	&models.PasswordReset{},
}

const migrationTemplate = `package migrations

import "gorm.io/gorm"

// Migration: {{.Name}}
// Created:   {{.CreatedAt}}

type {{.FuncName}} struct{}

func (m *{{.FuncName}}) Name() string { return "{{.Name}}" }

func (m *{{.FuncName}}) Up(db *gorm.DB) error {
	return db.Exec(` + "`" + `{{.UpSQL}}` + "`" + `).Error
}

func (m *{{.FuncName}}) Down(db *gorm.DB) error {
	return db.Exec(` + "`" + `{{.DownSQL}}` + "`" + `).Error
}

func init() {
	Register(&{{.FuncName}}{})
}
`

type migrationData struct {
	Name      string
	FuncName  string
	CreatedAt string
	UpSQL     string
	DownSQL   string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run scripts/migrate_create.go <migration_name>")
		os.Exit(1)
	}

	name := os.Args[1]

	cfg := config.Load()

	// Logger must be initialized before storage
	logger.Init(cfg.App.Env)

	db, err := storage.ConnectPostgres(&cfg.Database)
	if err != nil {
		fmt.Fprintf(os.Stderr, "db connection failed: %v\n", err)
		os.Exit(1)
	}

	upSQL, downSQL, err := generateDiff(db)
	if err != nil {
		fmt.Fprintf(os.Stderr, "diff failed: %v\n", err)
		os.Exit(1)
	}

	if strings.TrimSpace(upSQL) == "" {
		fmt.Println("no schema changes detected — migration not created")
		return
	}

	timestamp := time.Now().Format("20060102150405")
	migrationName := fmt.Sprintf("%s_%s", timestamp, name)
	outPath := filepath.Join("migrations", migrationName+".go")
	funcName := toPascalCase(name)

	data := migrationData{
		Name:      migrationName,
		FuncName:  funcName,
		CreatedAt: time.Now().Format(time.RFC3339),
		UpSQL:     "\n\t" + strings.ReplaceAll(strings.TrimSpace(upSQL), "\n", "\n\t") + "\n",
		DownSQL:   "\n\t" + strings.ReplaceAll(strings.TrimSpace(downSQL), "\n", "\n\t") + "\n",
	}

	tmpl, err := template.New("migration").Parse(migrationTemplate)
	if err != nil {
		fmt.Fprintf(os.Stderr, "template error: %v\n", err)
		os.Exit(1)
	}

	f, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write migration: %v\n", err)
		os.Exit(1)
	}

	// Update migrations/all/all.go
	if err := updateAllGo(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to update all.go: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("created migration: %s\n", outPath)
	fmt.Printf("updated:  migrations/all/all.go\n")
}

// generateDiff uses GORM's migrator to produce SQL statements for pending changes.
func generateDiff(db *gorm.DB) (upSQL, downSQL string, err error) {
	migrator := db.Migrator()
	var upStmts, downStmts []string

	for _, model := range allModels {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(model); err != nil {
			return "", "", fmt.Errorf("failed to parse model: %w", err)
		}
		tableName := stmt.Table

		if !migrator.HasTable(model) {
			// Table doesn't exist — generate CREATE TABLE
			sql, err := createTableSQL(db, model, tableName)
			if err != nil {
				return "", "", err
			}
			upStmts = append(upStmts, sql)
			downStmts = append(downStmts, fmt.Sprintf("DROP TABLE IF EXISTS %s;", tableName))
		} else {
			// Table exists — check for missing columns
			colStmts, colDownStmts, err := missingColumnsSQL(db, model, tableName)
			if err != nil {
				return "", "", err
			}
			upStmts = append(upStmts, colStmts...)
			downStmts = append(downStmts, colDownStmts...)
		}
	}

	return strings.Join(upStmts, "\n"), strings.Join(downStmts, "\n"), nil
}

// createTableSQL generates a CREATE TABLE statement by running AutoMigrate
// on a temp connection with DryRun mode.
func createTableSQL(db *gorm.DB, model interface{}, tableName string) (string, error) {
	var sqls []string

	dryDB := db.Session(&gorm.Session{DryRun: true})
	result := dryDB.Migrator().CreateTable(model)
	_ = result // DryRun doesn't execute

	// Use GORM's CreateTable statement capture
	stmt := db.Session(&gorm.Session{DryRun: true}).Create(model).Statement
	if stmt != nil && stmt.SQL.String() != "" {
		_ = stmt
	}

	// Fallback: build CREATE TABLE from parsed fields
	sql, err := buildCreateTableSQL(db, model, tableName)
	if err != nil {
		return "", err
	}
	sqls = append(sqls, sql)
	return strings.Join(sqls, "\n"), nil
}

// buildCreateTableSQL constructs a CREATE TABLE SQL from GORM model fields.
func buildCreateTableSQL(db *gorm.DB, model interface{}, tableName string) (string, error) {
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(model); err != nil {
		return "", fmt.Errorf("parse error: %w", err)
	}

	var cols []string
	var indexes []string

	for _, field := range stmt.Schema.Fields {
		if field.DBName == "" {
			continue
		}
		col := fmt.Sprintf("\t%s %s", field.DBName, gormTypeToSQL(field))
		if field.PrimaryKey {
			col += " PRIMARY KEY"
		}
		if field.NotNull && !field.PrimaryKey {
			col += " NOT NULL"
		}
		if field.HasDefaultValue && field.DefaultValue != "" {
			col += fmt.Sprintf(" DEFAULT %s", field.DefaultValue)
		}
		cols = append(cols, col)

		// Unique index
		if field.UniqueIndex != "" {
			indexes = append(indexes,
				fmt.Sprintf("CREATE UNIQUE INDEX IF NOT EXISTS idx_%s_%s ON %s(%s);",
					tableName, field.DBName, tableName, field.DBName))
		} else if _, ok := field.TagSettings["INDEX"]; ok {
			indexes = append(indexes,
				fmt.Sprintf("CREATE INDEX IF NOT EXISTS idx_%s_%s ON %s(%s);",
					tableName, field.DBName, tableName, field.DBName))
		}
	}

	sql := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n%s\n);",
		tableName, strings.Join(cols, ",\n"))

	if len(indexes) > 0 {
		sql += "\n" + strings.Join(indexes, "\n")
	}

	return sql, nil
}

// missingColumnsSQL returns ALTER TABLE statements for columns that exist in
// the model but not in the DB.
func missingColumnsSQL(db *gorm.DB, model interface{}, tableName string) (up, down []string, err error) {
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(model); err != nil {
		return nil, nil, err
	}

	for _, field := range stmt.Schema.Fields {
		if field.DBName == "" {
			continue
		}
		if !db.Migrator().HasColumn(model, field.DBName) {
			colDef := fmt.Sprintf("%s %s", field.DBName, gormTypeToSQL(field))
			if field.NotNull && field.DefaultValue != "" {
				colDef += fmt.Sprintf(" NOT NULL DEFAULT %s", field.DefaultValue)
			}
			up = append(up,
				fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS %s;", tableName, colDef))
			down = append(down,
				fmt.Sprintf("ALTER TABLE %s DROP COLUMN IF EXISTS %s;", tableName, field.DBName))
		}
	}
	return up, down, nil
}

// gormTypeToSQL maps GORM schema field types to PostgreSQL column definitions.
func gormTypeToSQL(field *schema.Field) string {
	// Check for explicit TYPE tag first
	if val, ok := field.TagSettings["TYPE"]; ok {
		return val
	}
	switch field.DataType {
	case schema.String:
		if field.Size > 0 {
			return fmt.Sprintf("VARCHAR(%d)", field.Size)
		}
		return "TEXT"
	case schema.Int:
		if field.Size <= 16 {
			return "SMALLINT"
		} else if field.Size <= 32 {
			return "INTEGER"
		}
		return "BIGINT"
	case schema.Uint:
		return "BIGINT"
	case schema.Float:
		return "DECIMAL"
	case schema.Bool:
		return "BOOLEAN"
	case schema.Time:
		return "TIMESTAMPTZ"
	case schema.Bytes:
		return "BYTEA"
	default:
		return "TEXT"
	}
}

func updateAllGo() error {
	allPath := filepath.Join("migrations", "all", "all.go")
	content, err := os.ReadFile(allPath)
	if err != nil {
		return err
	}

	module := moduleFromGoMod()
	importLine := fmt.Sprintf(`	_ "%s/migrations"`, module)

	if strings.Contains(string(content), importLine) {
		return nil
	}

	newContent := buildAllGo(string(content), importLine)
	return os.WriteFile(allPath, []byte(newContent), 0644)
}

func buildAllGo(content, importLine string) string {
	if strings.Contains(content, "import (") {
		return strings.Replace(content, "import (", "import (\n"+importLine, 1)
	}
	lines := strings.Split(content, "\n")
	var pkgIdx int
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "package ") {
			pkgIdx = i
			break
		}
	}
	before := strings.Join(lines[:pkgIdx+1], "\n")
	after := strings.Join(lines[pkgIdx+1:], "\n")
	return before + "\n\nimport (\n" + importLine + "\n)\n" + after
}

func moduleFromGoMod() string {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not read go.mod")
		os.Exit(1)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimPrefix(line, "module ")
		}
	}
	fmt.Fprintln(os.Stderr, "module not found in go.mod")
	os.Exit(1)
	return ""
}

func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}
