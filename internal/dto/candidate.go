package dto

type UploadResponse struct {
	CVFileID            uint `json:"cv_id"`
	ProjectReportFileID uint `json:"project_report_id"`
}

type EvaluateRequest struct {
	CVFileID            uint   `json:"cv_id"`
	ProjectReportFileID uint   `json:"project_report_id"`
	JobTitle            string `json:"job_title"`
}

type EvaluateResponse struct {
	ID     uint   `json:"id"`
	Status string `json:"status"`
}

type ResultResponse struct {
	ID     uint          `json:"id"`
	Status string        `json:"status"`
	Result *ResultDetail `json:"result,omitempty"`
}

type ResultDetail struct {
	CVMatchRate     float64 `json:"cv_match_rate"`
	CVFeedback      string  `json:"cv_feedback"`
	ProjectScore    float64 `json:"project_score"`
	ProjectFeedback string  `json:"project_feedback"`
	OverallSummary  string  `json:"overall_summary"`
}