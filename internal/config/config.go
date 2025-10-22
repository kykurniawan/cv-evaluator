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
		geminiAPIKey: getEnv("LLM_GEMINI_API_KEY", ""),
		geminiModel:  getEnv("LLM_GEMINI_MODEL", "gemini-2.5-flash"),
	}

	vectorstoreCfg = &vectorstore{
		qdrantHost:     getEnv("VECTOR_STORE_QDRANT_HOST", "localhost"),
		qdrantPort:     getEnvAsInt("VECTOR_STORE_QDRANT_PORT", 6334),
		collectionName: getEnv("VECTOR_STORE_COLLECTION_NAME", "ground_truth"),
	}

	storageCfg = &storage{
		localStorageBaseDir: getEnv("STORAGE_LOCAL_BASE_DIR", "storage"),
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
