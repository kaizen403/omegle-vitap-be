package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AgoraAppID          string
	AgoraAppCertificate string
	Port                string
	Environment         string
	AllowedOrigins      []string
}

// Load loads configuration from environment variables
func Load() *Config {
	// Load .env file if it exists (for local development)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	config := &Config{
		AgoraAppID:          os.Getenv("AGORA_APP_ID"),
		AgoraAppCertificate: os.Getenv("AGORA_APP_CERTIFICATE"),
		Port:                getEnvOrDefault("PORT", "8080"),
		Environment:         getEnvOrDefault("ENVIRONMENT", "development"),
		AllowedOrigins:      parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS")),
	}

	// Validate required fields
	if config.AgoraAppID == "" {
		log.Fatal("AGORA_APP_ID is required")
	}
	if config.AgoraAppCertificate == "" {
		log.Fatal("AGORA_APP_CERTIFICATE is required")
	}

	return config
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseAllowedOrigins(originsStr string) []string {
	if originsStr == "" {
		return []string{"*"} // Default to allow all in development
	}
	origins := strings.Split(originsStr, ",")
	for i, origin := range origins {
		origins[i] = strings.TrimSpace(origin)
	}
	return origins
}
