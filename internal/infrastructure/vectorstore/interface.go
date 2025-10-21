package vectorstore

import "context"

type DocumentType string

const (
	DocTypeJobDescription DocumentType = "job_description"
	DocTypeCaseStudy      DocumentType = "case_study"
	DocTypeCVRubric       DocumentType = "cv_rubric"
	DocTypeProjectRubric  DocumentType = "project_rubric"
)

type Service interface {
	Initialize(ctx context.Context) error
	IngestDocumentWithEmbedding(ctx context.Context, id, text string, docType DocumentType, embedding []float32) error
	SearchByType(ctx context.Context, query []float32, docType DocumentType, limit int) ([]Document, error)
}
