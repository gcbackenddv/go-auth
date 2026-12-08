package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// LoadEnv loads exactly one env file:
//   - APP_ENV=production (shell or .env.production) → .env.production only
//   - APP_ENV=development|local (shell or .env) → .env only
//   - otherwise → .env
func LoadEnv() {
	envFile := resolveEnvFile()
	if err := godotenv.Load(envFile); err != nil {
		log.Printf("%s not found, using system environment", envFile)
	} else {
		log.Printf("Loaded environment from %s", envFile)
	}
}

func resolveEnvFile() string {
	switch strings.TrimSpace(os.Getenv("APP_ENV")) {
	case "production":
		return ".env.production"
	case "development", "local":
		return ".env"
	}

	if peekEnvVar(".env.production", "APP_ENV") == "production" {
		return ".env.production"
	}

	return ".env"
}

func peekEnvVar(filename, key string) string {
	data, err := os.ReadFile(filename)
	if err != nil {
		return ""
	}

	prefix := key + "="
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
	}

	return ""
}
