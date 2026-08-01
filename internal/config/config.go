package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv      string
	Port        string
	DatabaseURL string
	AllowedOrigins []string
}

func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		Port:        getEnv("PORT", "8098"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		AllowedOrigins: parseCommaSeparated(
			getEnv(
				"ALLOWED_ORIGINS",
				"http://localhost:3000,http://localhost:5173",
			),
		),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}


func parseCommaSeparated(value string) []string{
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		item := strings.TrimSpace(part)

		if item != "" {
			result = append(result, item)
		}
	}

	return result
}
