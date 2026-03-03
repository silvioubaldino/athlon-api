package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DatabaseURL       string
	FirebaseProjectID string
	Port              string
	Env               string
	CORSOrigins       string
}

// Load reads environment variables and returns a Config. Returns an error if
// any required variable is missing.
// It also attempts to load a .env file from the current directory (useful for local development).
// If no .env file is found, it silently continues (production environments use real env vars).
func Load() (*Config, error) {
	// Load .env file if it exists (ignored in production where env vars are set directly)
	_ = godotenv.Load()

	required := map[string]*string{}

	cfg := &Config{}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("required environment variable not set: DATABASE_URL")
	}
	cfg.DatabaseURL = databaseURL
	_ = required

	firebaseProjectID := os.Getenv("FIREBASE_PROJECT_ID")
	if firebaseProjectID == "" {
		return nil, fmt.Errorf("required environment variable not set: FIREBASE_PROJECT_ID")
	}
	cfg.FirebaseProjectID = firebaseProjectID

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	cfg.Port = port

	env := os.Getenv("ENV")
	if env == "" {
		env = "production"
	}
	cfg.Env = env

	cfg.CORSOrigins = os.Getenv("CORS_ORIGINS")

	return cfg, nil
}
