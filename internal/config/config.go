package config

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func Load(envFile string) {
	if envFile == "" {
		envFile = ".env"
	}

	logrus.WithField("file", envFile).Info("loading env file")

	godotenv.Load(envFile)

	serverCfg = &server{
		port: getEnv("SERVER_PORT", "8080"),
	}

	databaseCfg = &database{
		dsn: getEnv("DATABASE_DSN", ""),
	}

	llmCfg = &llm{
		geminiAPIKey: getEnv("GEMINI_API_KEY", ""),
		geminiModel:  getEnv("GEMINI_MODEL", "gemini-2.5-flash"),
	}
}

func getEnv(key string, defaultValue string) string {
	env := os.Getenv(key)
	if env == "" {
		return defaultValue
	}
	return env
}
