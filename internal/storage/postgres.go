package storage

import (
	"fmt"

	"github.com/mike7772/go-boilerplate/internal/config"
	"github.com/mike7772/go-boilerplate/internal/models"
	"github.com/mike7772/go-boilerplate/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectPostgres(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
	)

	gormCfg := &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)

	logger.Log.Info("PostgreSQL connected")
	DB = db
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	logger.Log.Info("Running auto migrations...")
	err := db.AutoMigrate(
		&models.User{},
		&models.UserAuth{},
		&models.Session{},
		&models.PasswordReset{},
	)
	if err != nil {
		logger.Log.Error("Migration failed", zap.Error(err))
		return err
	}
	logger.Log.Info("Migrations complete")
	return nil
}
