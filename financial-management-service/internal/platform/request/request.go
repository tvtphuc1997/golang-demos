package request

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/objectid"
)

const userIDKey = "userID"

func SetUserID(c *gin.Context, id bson.ObjectID) {
	c.Set(userIDKey, id)
}

func UserID(c *gin.Context) bson.ObjectID {
	id, _ := c.Get(userIDKey)
	userID, _ := id.(bson.ObjectID)
	return userID
}

func PathID(c *gin.Context, name string) (bson.ObjectID, error) {
	return objectid.Parse(c.Param(name), name)
}

func BindJSON(c *gin.Context, dst any) error {
	if err := c.ShouldBindJSON(dst); err != nil {
		return describe(err)
	}
	return nil
}

func BindQuery(c *gin.Context, dst any) error {
	if err := c.ShouldBindQuery(dst); err != nil {
		return describe(err)
	}
	return nil
}
