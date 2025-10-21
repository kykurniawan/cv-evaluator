package llm

import "context"

type Service interface {
	EvaluateCV(ctx context.Context, cvText, jobTitle, ragContext string) (float64, string, error)
	EvaluateProject(ctx context.Context, reportText, jobTitle, ragContext string) (float64, string, error)
	Synthesize(ctx context.Context, cvMatchRate float64, cvFeedback string, projectScore float64, projectFeedback string, jobTitle string) (string, error)
}
