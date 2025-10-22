package config

import (
	"os"
	"strconv"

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
		port:         getEnv("SERVER_PORT", "8080"),
		authUser:     getEnv("SERVER_AUTH_USER", ""),
		authPassword: getEnv("SERVER_AUTH_PASSWORD", ""),
	}

	databaseCfg = &database{
		dsn: getEnv("DATABASE_DSN", ""),
	}

	llmCfg = &llm{
		geminiAPIKey: getEnv("GEMINI_API_KEY", ""),
		geminiModel:  getEnv("GEMINI_MODEL", "gemini-2.5-flash"),
	}

	vectorstoreCfg = &vectorstore{
		qdrantHost: getEnv("QDRANT_HOST", "localhost"),
		qdrantPort: getEnvAsInt("QDRANT_PORT", 6334),
	}
}

func getEnv(key string, defaultValue string) string {
	env := os.Getenv(key)
	if env == "" {
		return defaultValue
	}
	return env
}

func getEnvAsInt(key string, defaultValue int) int {
	env := os.Getenv(key)
	if env == "" {
		return defaultValue
	}
	intValue, err := strconv.Atoi(env)
	if err != nil {
		logrus.WithError(err).WithField("key", key).WithField("default", defaultValue).Warn("failed to parse env as int, use default instead")
		return defaultValue
	}
	return intValue
}
