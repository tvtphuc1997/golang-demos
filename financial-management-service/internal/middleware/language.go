package middleware

import (
	"github.com/gin-gonic/gin"

	"financial-management-service/internal/platform/i18n"
)

func Language() gin.HandlerFunc {
	return func(c *gin.Context) {
		lang := i18n.Parse(c.GetHeader("Accept-Language"))
		c.Request = c.Request.WithContext(i18n.WithLang(c.Request.Context(), lang))
		c.Next()
	}
}
