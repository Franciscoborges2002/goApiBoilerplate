package routers

import (
	"fmt"
	controller "goApiBoilerplate/controllers"
	model "goApiBoilerplate/models"
	"goApiBoilerplate/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(cfg model.EnvConfig, db *gorm.DB) *gin.Engine {
	router := gin.Default()

	/* SERVICES */
	userService := services.NewUserService(db)
	/* CONTROLLERS */
	healthMetricsController := controller.NewHealthMetricsController()
	userController := controller.NewUserController(userService)

	version := fmt.Sprintf("/api/%s", cfg.Version)

	api := router.Group(version)
	{
		// Health check
		api.GET("/health", healthMetricsController.Health)
		api.GET("/metrics", healthMetricsController.Metrics) //PROMETHEUS metrics

		/* Another endpoints */
		api.GET("/user/:id", userController.GetById)
		api.GET("/user", userController.GetList)
	}
	return router
}
