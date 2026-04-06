package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	apperrors "github.com/mike7772/go-boilerplate/internal/errors"
	"github.com/mike7772/go-boilerplate/internal/utils"
	"github.com/mike7772/go-boilerplate/pkg/response"
)

// Auth validates the JWT access token and injects user_id + email into context.
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, apperrors.Unauthorized("missing or invalid authorization header"))
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := utils.ParseAccessToken(tokenStr, secret)
		if err != nil {
			response.Error(c, apperrors.Unauthorized("invalid or expired token"))
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Next()
	}
}
