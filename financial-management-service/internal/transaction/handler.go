package transaction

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
	var filter ListFilter
	if err := request.BindQuery(c, &filter); err != nil {
		response.Error(c, err)
		return
	}

	items, meta, err := h.service.List(c.Request.Context(), request.UserID(c), filter)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.List(c, items, meta)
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
