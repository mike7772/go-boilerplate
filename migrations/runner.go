package migrations

import (
	"fmt"
	"sort"

	"gorm.io/gorm"
)

// Migration is the interface every migration file must implement.
type Migration interface {
	Name() string
	Up(db *gorm.DB) error
	Down(db *gorm.DB) error
}

// registry holds all registered migrations in order.
var registry []Migration

// Register adds a migration to the registry. Call this in each migration file's init().
func Register(m Migration) {
	registry = append(registry, m)
}

// RunUp runs all pending migrations.
func RunUp(db *gorm.DB) error {
	if err := ensureTable(db); err != nil {
		return err
	}

	sort.Slice(registry, func(i, j int) bool {
		return registry[i].Name() < registry[j].Name()
	})

	for _, m := range registry {
		applied, err := isApplied(db, m.Name())
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		fmt.Printf("applying migration: %s\n", m.Name())
		if err := m.Up(db); err != nil {
			return fmt.Errorf("migration %s failed: %w", m.Name(), err)
		}
		if err := markApplied(db, m.Name()); err != nil {
			return err
		}
		fmt.Printf("applied:  %s\n", m.Name())
	}
	return nil
}

// RunDown rolls back the last applied migration.
func RunDown(db *gorm.DB) error {
	if err := ensureTable(db); err != nil {
		return err
	}

	var last struct{ Name string }
	if err := db.Raw(`SELECT name FROM schema_migrations ORDER BY applied_at DESC LIMIT 1`).
		Scan(&last).Error; err != nil || last.Name == "" {
		fmt.Println("nothing to roll back")
		return nil
	}

	for _, m := range registry {
		if m.Name() != last.Name {
			continue
		}
		fmt.Printf("rolling back: %s\n", m.Name())
		if err := m.Down(db); err != nil {
			return fmt.Errorf("rollback %s failed: %w", m.Name(), err)
		}
		return db.Exec(`DELETE FROM schema_migrations WHERE name = ?`, m.Name()).Error
	}
	return fmt.Errorf("migration %s not found in registry", last.Name)
}

func ensureTable(db *gorm.DB) error {
	return db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name       TEXT        PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`).Error
}

func isApplied(db *gorm.DB, name string) (bool, error) {
	var count int64
	err := db.Raw(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, name).Scan(&count).Error
	return count > 0, err
}

func markApplied(db *gorm.DB, name string) error {
	return db.Exec(`INSERT INTO schema_migrations (name) VALUES (?)`, name).Error
}
