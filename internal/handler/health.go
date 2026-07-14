package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ManTT-Data/golang-course/internal/service"
)

type Health interface {
	HealthCheck(c *gin.Context)
}

type health struct {
	svc service.Health
}

// NewHealth creates a new Health handler instance
func NewHealth(svc service.Health) Health {
	return &health{svc: svc}
}

// HealthCheck handles GET /health-check
func (h *health) HealthCheck(c *gin.Context) {
	info := h.svc.GetHealthInfo()
	c.JSON(http.StatusOK, info)
}
