package controller

import (
	"time"

	"goApiBoilerplate/utils"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type HealthController struct{}

func NewHealthMetricsController() *HealthController {
	return &HealthController{}
}

func (ctrl *HealthController) Health(c *gin.Context) {
	utils.Success(c, "API is healthy", gin.H{
		"uptime": time.Now().Format(time.RFC3339),
	})
}

func (ctrl *HealthController) Metrics(c *gin.Context) {
	utils.Success(c, "API is healthy", promhttp.Handler())
}
