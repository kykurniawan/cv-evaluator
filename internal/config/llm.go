package config

type LLMConfig struct {
	geminiAPIKey         string
	geminiModel          string
	geminiEmbeddingModel string
	geminiTemperature    float64
}

var llmCfg *LLMConfig

func LLM() *LLMConfig {
	return llmCfg
}

func (l *LLMConfig) GeminiAPIKey() string {
	return l.geminiAPIKey
}

func (l *LLMConfig) GeminiModel() string {
	return l.geminiModel
}

func (l *LLMConfig) GeminiEmbeddingModel() string {
	return l.geminiEmbeddingModel
}

func (l *LLMConfig) GeminiTemperature() float64 {
	return l.geminiTemperature
}
