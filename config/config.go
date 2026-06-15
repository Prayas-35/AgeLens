package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port   string
	DBDSN  string
	AppEnv string
}

// LoadConfig reads configuration from the environment
func LoadConfig() *Config {
	// Attempt to load .env file, but do not error if it does not exist
	_ = godotenv.Load()

	port := getEnv("PORT", "5286")
	// If the port doesn't start with a colon, we can add it later or keep it as is.
	// But Fiber listens on ":PORT" or "host:PORT". Let's handle formatting.
	if port[0] != ':' {
		port = ":" + port
	}

	return &Config{
		Port:   port,
		DBDSN:  getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"),
		AppEnv: getEnv("APP_ENV", "development"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
