package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/rudra/omeagle-vitap-backend/config"
	"github.com/rudra/omeagle-vitap-backend/handlers"
	"github.com/rudra/omeagle-vitap-backend/routes"
	"github.com/rudra/omeagle-vitap-backend/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Set Gin mode based on environment
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize services
	tokenService := services.NewTokenService(cfg.AgoraAppID, cfg.AgoraAppCertificate)

	// Initialize handlers
	tokenHandler := handlers.NewTokenHandler(tokenService)

	// Initialize Gin router
	router := gin.New()

	// Setup routes
	routes.SetupRoutes(router, tokenHandler, cfg)

	// Start server
	log.Printf("🚀 Server starting on port %s in %s mode", cfg.Port, cfg.Environment)
	log.Printf("📡 Agora App ID: %s", cfg.AgoraAppID)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}
