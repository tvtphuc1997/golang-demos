package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/response"
)

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		slog.ErrorContext(c.Request.Context(), "panic recovered",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"panic", recovered,
		)
		response.Error(c, apperror.Internal())
	})
}
