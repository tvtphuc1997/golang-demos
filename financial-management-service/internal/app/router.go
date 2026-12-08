package app

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"financial-management-service/internal/account"
	"financial-management-service/internal/auth"
	"financial-management-service/internal/budget"
	"financial-management-service/internal/category"
	"financial-management-service/internal/config"
	"financial-management-service/internal/dashboard"
	"financial-management-service/internal/middleware"
	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/request"
	"financial-management-service/internal/platform/response"
	"financial-management-service/internal/platform/token"
	"financial-management-service/internal/transaction"
)

const maxBodyBytes = 1 << 20

type handlers struct {
	auth        *auth.Handler
	account     *account.Handler
	category    *category.Handler
	transaction *transaction.Handler
	budget      *budget.Handler
	dashboard   *dashboard.Handler
}

func newRouter(cfg config.Config, tokens *token.Manager, h handlers) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	request.UseJSONFieldNames()

	r := gin.New()
	r.Use(
		middleware.RequestLogger(),
		middleware.Language(),
		middleware.Recovery(),
		middleware.BodyLimit(maxBodyBytes),
		middleware.CORS(cfg.CORSOrigins),
	)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.NoRoute(func(c *gin.Context) {
		response.Error(c, apperror.NotFound("route.not_found"))
	})

	api := r.Group("/api/v1")
	protected := api.Group("", middleware.Auth(tokens))

	h.auth.RegisterRoutes(api, protected)
	h.account.RegisterRoutes(protected)
	h.category.RegisterRoutes(protected)
	h.transaction.RegisterRoutes(protected)
	h.budget.RegisterRoutes(protected)
	h.dashboard.RegisterRoutes(protected)

	return r
}
