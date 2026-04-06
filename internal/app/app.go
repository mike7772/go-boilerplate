package app

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mike7772/go-boilerplate/internal/config"
	"github.com/mike7772/go-boilerplate/internal/handlers"
	"github.com/mike7772/go-boilerplate/internal/middleware"
	"github.com/mike7772/go-boilerplate/internal/repository"
	"github.com/mike7772/go-boilerplate/internal/services"
	"github.com/mike7772/go-boilerplate/internal/storage"
	"github.com/mike7772/go-boilerplate/pkg/logger"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type App struct {
	Server *http.Server
	DB     *gorm.DB
	Redis  *redis.Client
}

func New(cfg *config.Config) *App {
	db := initPostgres(cfg)
	rdb := initRedis(cfg)
	initMinio(cfg)

	router := buildRouter(cfg, db, rdb)

	return &App{
		Server: &http.Server{
			Addr:         ":" + cfg.App.Port,
			Handler:      router,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		DB:    db,
		Redis: rdb,
	}
}

func buildRouter(cfg *config.Config, db *gorm.DB, rdb *redis.Client) *gin.Engine {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Wire dependencies
	userRepo    := repository.NewUserRepository(db)
	authRepo    := repository.NewAuthRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	userSvc := services.NewUserService(userRepo)
	authSvc := services.NewAuthService(userRepo, authRepo, sessionRepo, cfg.App.Secret)

	userHandler := handlers.NewUserHandler(userSvc)
	authHandler := handlers.NewAuthHandler(authSvc)

	registerRoutes(r, cfg, rdb, userHandler, authHandler)

	return r
}

func initPostgres(cfg *config.Config) *gorm.DB {
	db, err := storage.ConnectPostgres(&cfg.Database)
	if err != nil {
		logger.Log.Fatal("postgres connection failed", zap.Error(err))
	}
	if err := storage.AutoMigrate(db); err != nil {
		logger.Log.Fatal("migration failed", zap.Error(err))
	}
	return db
}

func initRedis(cfg *config.Config) *redis.Client {
	rdb, err := storage.ConnectRedis(&cfg.Redis)
	if err != nil {
		logger.Log.Fatal("redis connection failed", zap.Error(err))
	}
	return rdb
}

func initMinio(cfg *config.Config) {
	if _, err := storage.ConnectMinio(&cfg.Minio); err != nil {
		logger.Log.Fatal("minio connection failed", zap.Error(err))
	}
}
