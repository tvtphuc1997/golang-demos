package crud

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/request"
	"financial-management-service/internal/platform/response"
)

func Create[Req, Res any](c *gin.Context, create func(ctx context.Context, userID bson.ObjectID, req Req) (Res, error)) {
	var req Req
	if err := request.BindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	item, err := create(c.Request.Context(), request.UserID(c), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, item)
}

func Update[Req, Res any](
	c *gin.Context,
	update func(ctx context.Context, userID, id bson.ObjectID, req Req) (Res, error),
) {
	id, err := request.PathID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	var req Req
	if err := request.BindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	item, err := update(c.Request.Context(), request.UserID(c), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, item)
}

func Delete(
	c *gin.Context,
	del func(ctx context.Context, userID, id bson.ObjectID) error,
) {
	id, err := request.PathID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}

	if err := del(c.Request.Context(), request.UserID(c), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
