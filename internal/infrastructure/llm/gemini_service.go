package llm

import (
	"context"
	"encoding/json"
	"evaluator/internal/config"
	"fmt"
	"strings"
	"time"

	"google.golang.org/genai"
)

type geminiService struct {
	client      *genai.Client
	model       string
	temperature float32
}

func NewGeminiService(cfg *config.LLMConfig) (Service, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: cfg.GeminiAPIKey(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &geminiService{
		client:      client,
		model:       cfg.GeminiModel(),
		temperature: float32(cfg.GeminiTemperature()),
	}, nil
}

func (s *geminiService) EvaluateCV(ctx context.Context, cvText, jobTitle, ragContext string) (float64, string, error) {
	prompt := getCVEvaluationPrompt(cvText, jobTitle, ragContext)

	responseText, err := s.generateWithRetry(ctx, prompt)
	if err != nil {
		return 0, "", fmt.Errorf("failed to generate cv evaluation: %w", err)
	}

	var response CVEvaluationResponse
	err = s.parseJSONResponse(responseText, &response)
	if err != nil {
		return 0, "", fmt.Errorf("failed to parse cv evaluation response: %w", err)
	}

	return response.MatchRate, response.Feedback, nil
}

func (s *geminiService) EvaluateProject(ctx context.Context, reportText, jobTitle, ragContext string) (float64, string, error) {
	prompt := getProjectEvaluationPrompt(reportText, jobTitle, ragContext)

	responseText, err := s.generateWithRetry(ctx, prompt)
	if err != nil {
		return 0, "", fmt.Errorf("failed to generate project evaluation: %w", err)
	}

	var response ProjectEvaluationResponse
	err = s.parseJSONResponse(responseText, &response)
	if err != nil {
		return 0, "", fmt.Errorf("failed to parse project evaluation response: %w", err)
	}

	return response.Score, response.Feedback, nil
}

func (s *geminiService) Synthesize(ctx context.Context, cvMatchRate float64, cvFeedback string, projectScore float64, projectFeedback string, jobTitle string) (string, error) {
	prompt := getSynthesisPrompt(cvMatchRate, cvFeedback, projectScore, projectFeedback, jobTitle)

	summary, err := s.generatePlainTextWithRetry(ctx, prompt)
	if err != nil {
		return "", fmt.Errorf("failed to generate synthesis: %w", err)
	}

	return strings.TrimSpace(summary), nil
}

func (s *geminiService) generateWithRetry(ctx context.Context, prompt string) (string, error) {
	maxRetries := 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		response, err := s.generate(ctx, prompt, true)
		if err == nil {
			return response, nil
		}

		lastErr = err
		if attempt < maxRetries {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
	}

	return "", fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

func (s *geminiService) generatePlainTextWithRetry(ctx context.Context, prompt string) (string, error) {
	maxRetries := 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		response, err := s.generate(ctx, prompt, false)
		if err == nil {
			return response, nil
		}

		lastErr = err
		if attempt < maxRetries {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
	}

	return "", fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

func (s *geminiService) generate(ctx context.Context, prompt string, useJSONMode bool) (string, error) {
	generateContentConfig := &genai.GenerateContentConfig{
		Temperature: genai.Ptr(s.temperature),
	}

	if useJSONMode {
		generateContentConfig.ResponseMIMEType = "application/json"
	}

	resp, err := s.client.Models.GenerateContent(ctx, s.model, genai.Text(prompt), generateContentConfig)
	if err != nil {
		return "", fmt.Errorf("GenerateContent failed: %w", err)
	}

	if resp == nil || len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no response generated")
	}

	if resp.Candidates[0].Content == nil || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	part := resp.Candidates[0].Content.Parts[0]
	if part == nil || part.Text == "" {
		return "", fmt.Errorf("no text in response part")
	}

	return part.Text, nil
}

func (s *geminiService) parseJSONResponse(responseText string, target any) error {
	cleaned := strings.TrimSpace(responseText)
	cleaned = strings.Trim(cleaned, "`")
	cleaned = strings.TrimPrefix(cleaned, "json")
	cleaned = strings.TrimSpace(cleaned)

	err := json.Unmarshal([]byte(cleaned), target)
	if err != nil {
		return fmt.Errorf("JSON unmarshal failed: %w (response: %s)", err, responseText)
	}

	return nil
}
