package dashboard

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

func (h *Handler) Get(c *gin.Context) {
	var query Query
	if err := request.BindQuery(c, &query); err != nil {
		response.Error(c, err)
		return
	}

	summary, err := h.service.Get(c.Request.Context(), request.UserID(c), query.Month)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, summary)
}

func (h *Handler) Trend(c *gin.Context) {
	var query TrendQuery
	if err := request.BindQuery(c, &query); err != nil {
		response.Error(c, err)
		return
	}

	trend, err := h.service.Trend(c.Request.Context(), request.UserID(c), query.Month, query.Period)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, trend)
}
