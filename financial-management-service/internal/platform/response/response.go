package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/i18n"
	"financial-management-service/internal/platform/pagination"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func List(c *gin.Context, data any, meta pagination.Meta) {
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

func Error(c *gin.Context, err error) {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		slog.ErrorContext(c.Request.Context(), "unexpected error",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"error", err,
		)
		appErr = apperror.Internal()
	}

	lang := i18n.FromContext(c.Request.Context())
	c.AbortWithStatusJSON(appErr.Status, gin.H{
		"error": errorBody{Code: appErr.Code, Message: appErr.Message(lang)},
	})
}
