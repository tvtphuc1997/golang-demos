package transaction

import (
	"github.com/gin-gonic/gin"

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
	var req SaveRequest
	if err := request.BindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	item, err := h.service.Create(c.Request.Context(), request.UserID(c), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, item)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := request.PathID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}
	var req SaveRequest
	if err := request.BindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	item, err := h.service.Update(c.Request.Context(), request.UserID(c), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, item)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := request.PathID(c, "id")
	if err != nil {
		response.Error(c, err)
		return
	}

	if err := h.service.Delete(c.Request.Context(), request.UserID(c), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
