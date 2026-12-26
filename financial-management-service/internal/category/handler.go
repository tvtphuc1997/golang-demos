package category

import (
	"github.com/gin-gonic/gin"

	"financial-management-service/internal/platform/crud"
	"financial-management-service/internal/platform/request"
	"financial-management-service/internal/platform/response"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	var query ListQuery
	if err := request.BindQuery(c, &query); err != nil {
		response.Error(c, err)
		return
	}

	items, err := h.service.List(c.Request.Context(), request.UserID(c), query.Type)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, items)
}

func (h *Handler) Create(c *gin.Context) {
	crud.Create(c, h.service.Create)
}

func (h *Handler) Update(c *gin.Context) {
	crud.Update(c, h.service.Update)
}

func (h *Handler) Delete(c *gin.Context) {
	crud.Delete(c, h.service.Delete)
}
