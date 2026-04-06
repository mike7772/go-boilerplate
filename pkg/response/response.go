package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/mike7772/go-boilerplate/internal/errors"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Success: true, Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{Success: true, Data: data})
}

func Error(c *gin.Context, err error) {
	if appErr, ok := err.(*apperrors.AppError); ok {
		c.JSON(appErr.Code, Response{Success: false, Error: appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, Response{Success: false, Error: "internal server error"})
}

func ValidationError(c *gin.Context, msg string) {
	c.JSON(http.StatusUnprocessableEntity, Response{Success: false, Error: msg})
}
