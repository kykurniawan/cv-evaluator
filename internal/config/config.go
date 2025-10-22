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

	serverCfg = &ServerConfig{
		port:         getEnv("SERVER_PORT", "8080"),
		authUser:     getEnv("SERVER_AUTH_USER", ""),
		authPassword: getEnv("SERVER_AUTH_PASSWORD", ""),
	}

	databaseCfg = &DatabaseConfig{
		dsn: getEnv("DATABASE_DSN", ""),
	}

	llmCfg = &LLMConfig{
		geminiAPIKey:         getEnv("LLM_GEMINI_API_KEY", ""),
		geminiModel:          getEnv("LLM_GEMINI_MODEL", "gemini-2.5-flash"),
		geminiEmbeddingModel: getEnv("LLM_GEMINI_EMBEDDING_MODEL", "text-embedding-004"),
		geminiTemperature:    getEnvAsFloat64("LLM_GEMINI_TEMPERATURE", 0.1),
	}

	vectorstoreCfg = &VectorstoreConfig{
		qdrantHost:     getEnv("VECTOR_STORE_QDRANT_HOST", "localhost"),
		qdrantPort:     getEnvAsInt("VECTOR_STORE_QDRANT_PORT", 6334),
		collectionName: getEnv("VECTOR_STORE_COLLECTION_NAME", "ground_truth"),
	}

	storageCfg = &StorageConfig{
		localStorageBaseDir: getEnv("STORAGE_LOCAL_BASE_DIR", "storage"),
	}

	ragCfg = &RAGConfig{
		groundTruthDir:        getEnv("RAG_GROUND_TRUTH_DIR", "ground_truth"),
		caseStudyFile:         getEnv("RAG_CASE_STUDY_FILE", "case_study_brief.pdf"),
		cvRubricFile:          getEnv("RAG_CV_RUBRIC_FILE", "cv_scoring_rubric.pdf"),
		projectRubricFile:     getEnv("RAG_PROJECT_RUBRIC_FILE", "project_scoring_rubric.pdf"),
		jobDescSubdir:         getEnv("RAG_JOB_DESC_SUBDIR", "job_descriptions"),
		chunkSize:             getEnvAsInt("RAG_CHUNK_SIZE", 500),
		chunkOverlap:          getEnvAsInt("RAG_CHUNK_OVERLAP", 50),
		searchLimitJobDesc:    getEnvAsInt("RAG_SEARCH_LIMIT_JOB_DESC", 3),
		searchLimitCVRubric:   getEnvAsInt("RAG_SEARCH_LIMIT_CV_RUBRIC", 2),
		searchLimitCaseStudy:  getEnvAsInt("RAG_SEARCH_LIMIT_CASE_STUDY", 3),
		searchLimitProjRubric: getEnvAsInt("RAG_SEARCH_LIMIT_PROJECT_RUBRIC", 2),
		snippetWordLimit:      getEnvAsInt("RAG_SNIPPET_WORD_LIMIT", 200),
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

func getEnvAsFloat64(key string, defaultValue float64) float64 {
	env := os.Getenv(key)
	if env == "" {
		return defaultValue
	}
	floatValue, err := strconv.ParseFloat(env, 64)
	if err != nil {
		logrus.WithError(err).WithField("key", key).WithField("default", defaultValue).Warn("failed to parse env as float64, use default instead")
		return defaultValue
	}
	return floatValue
}
