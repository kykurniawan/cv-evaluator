package config

type llm struct {
	geminiAPIKey string
	geminiModel  string
}

var llmCfg *llm

func LLM() *llm {
	return llmCfg
}

func (l *llm) GeminiAPIKey() string {
	return l.geminiAPIKey
}

func (l *llm) GeminiModel() string {
	return l.geminiModel
}