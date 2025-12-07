package main

import (
	"goApiBoilerplate/helpers"
	"goApiBoilerplate/middlewares"
	routers "goApiBoilerplate/router"
	"log"

	"goApiBoilerplate/db"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := helpers.LoadEnvConfig()
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middlewares.SecurityHeaders()) //Use better security headers
	r.Use(middlewares.CORSPolicy(cfg))   //Use cors

	switch cfg.Env {
	case "development":
		gin.SetMode(gin.DebugMode)
	case "production":
		gin.SetMode(gin.ReleaseMode)
	default:
		gin.SetMode(gin.ReleaseMode)
	}

	/* Start DB */
	db := db.InitDBConnection(cfg)

	/* Start Router */
	router := routers.SetupRouter(*cfg, db)

	if err := router.Run(cfg.HTTPPORT); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
