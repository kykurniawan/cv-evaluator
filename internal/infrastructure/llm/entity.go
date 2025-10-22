package llm

type CVEvaluationResponse struct {
	MatchRate float64 `json:"match_rate"`
	Feedback  string  `json:"feedback"`
}

type ProjectEvaluationResponse struct {
	Score    float64 `json:"score"`
	Feedback string  `json:"feedback"`
}