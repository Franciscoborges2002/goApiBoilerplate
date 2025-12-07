package middlewares

import (
	"fmt"
	"goApiBoilerplate/models"

	"github.com/gin-gonic/gin"
)

// CORSPolicy is a middleware that adds CORS headers to the response
func CORSPolicy(cfg *models.EnvConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		ownOrigin := fmt.Sprintf("http://localhost:%s", cfg.HTTPPORT)

		// In dev you can loosen this, or load from config/env
		allowedOrigins := map[string]bool{
			ownOrigin: true,
		}

		if allowedOrigins[origin] {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Vary", "Origin")
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		} else {
			// fallback: no Origin or not allowed
			c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		}

		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

		// Handle preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
