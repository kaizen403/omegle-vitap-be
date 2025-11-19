package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/rudra/omeagle-vitap-backend/config"
	"github.com/rudra/omeagle-vitap-backend/handlers"
	"github.com/rudra/omeagle-vitap-backend/middleware"
)

// SetupRoutes configures all application routes
func SetupRoutes(router *gin.Engine, tokenHandler *handlers.TokenHandler, cfg *config.Config) {
	// Apply global middleware
	router.Use(middleware.CORS(cfg.AllowedOrigins))
	router.Use(middleware.Logger())
	router.Use(middleware.ErrorHandler())

	// Health check endpoint (public - no auth required)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "omeagle-vitap-backend",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Token generation endpoint (no auth required)
		token := v1.Group("/token")
		{
			token.POST("/rtc", tokenHandler.GenerateRTCToken)
		}
	}
}
