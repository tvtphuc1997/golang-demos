package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/request"
	"financial-management-service/internal/platform/response"
	"financial-management-service/internal/platform/token"
)

func Auth(tokens *token.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || raw == "" {
			response.Error(c, apperror.Unauthorized("auth.missing_token"))
			return
		}

		subject, err := tokens.Parse(raw)
		if err != nil {
			response.Error(c, apperror.Unauthorized("auth.invalid_token"))
			return
		}

		userID, err := bson.ObjectIDFromHex(subject)
		if err != nil {
			response.Error(c, apperror.Unauthorized("auth.invalid_token"))
			return
		}

		request.SetUserID(c, userID)
		c.Next()
	}
}
