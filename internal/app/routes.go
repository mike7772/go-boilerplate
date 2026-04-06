package app

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mike7772/go-boilerplate/internal/config"
	"github.com/mike7772/go-boilerplate/internal/handlers"
	"github.com/mike7772/go-boilerplate/internal/middleware"
	"github.com/redis/go-redis/v9"
)

func registerRoutes(
	r *gin.Engine,
	cfg *config.Config,
	rdb *redis.Client,
	userHandler *handlers.UserHandler,
	authHandler *handlers.AuthHandler,
) {
	v1 := r.Group("/api/v1")

	// Auth routes
	auth := v1.Group("/auth")
	auth.Use(middleware.RateLimit(rdb, 10, time.Minute))
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/logout", authHandler.Logout)
		auth.POST("/logout-all", middleware.Auth(cfg.App.Secret), authHandler.LogoutAll)
		auth.POST("/forgot-password", authHandler.ForgotPassword)
		auth.POST("/reset-password", authHandler.ResetPassword)
	}

	// User routes
	users := v1.Group("/users")
	{
		users.POST("", userHandler.Create)
		users.GET("/me", middleware.Auth(cfg.App.Secret), userHandler.GetMe)
	}
}
