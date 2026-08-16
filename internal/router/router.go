package router

import (
	"context"

	"github.com/gin-gonic/gin"

	"personal-finance-api/internal/handler"
	"personal-finance-api/internal/middleware"
)

func New(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(context.Background())
		c.Next()
	})
	r.Use(middleware.Logger(), middleware.Recovery())

	r.GET("/healthz", h.Health)

	v1 := r.Group("/api/v1")
	{
		v1.POST("/transactions", h.Create)
		v1.GET("/transactions", h.List)
		v1.GET("/summary/monthly", h.MonthlySummary)
		v1.PUT("/transactions/:id", h.Update)
		v1.DELETE("/transactions/:id", h.Delete)
	}

	return r
}
