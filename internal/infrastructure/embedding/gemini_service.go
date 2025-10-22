package embedding

import (
	"context"
	"evaluator/internal/config"
	"fmt"

	"google.golang.org/genai"
)

type geminiEmbeddingService struct {
	client *genai.Client
	model  string
}

func NewGeminiEmbeddingService(cfg *config.LLMConfig) (Service, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: cfg.GeminiAPIKey(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &geminiEmbeddingService{
		client: client,
		model:  cfg.GeminiEmbeddingModel(),
	}, nil
}

func (s *geminiEmbeddingService) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	content := &genai.Content{
		Parts: []*genai.Part{
			{Text: text},
		},
	}

	resp, err := s.client.Models.EmbedContent(ctx, s.model, []*genai.Content{content}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	if resp == nil || len(resp.Embeddings) == 0 || resp.Embeddings[0] == nil || len(resp.Embeddings[0].Values) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return resp.Embeddings[0].Values, nil
}
