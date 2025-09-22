package routers

import (
	"github.com/gin-gonic/gin"
)

// setupHealthCheck configures health check endpoint
func setupHealthCheck(router *gin.Engine) {
	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
}
