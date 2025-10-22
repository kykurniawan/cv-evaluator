package service

import (
	"context"
	"evaluator/internal/config"
	"evaluator/internal/infrastructure/embedding"
	"evaluator/internal/infrastructure/pdf"
	"evaluator/internal/infrastructure/vectorstore"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
)

type RAG interface {
	InitializeGroundTruth(ctx context.Context) error
	RetrieveContextForCV(ctx context.Context, cvText string) (string, error)
	RetrieveContextForProject(ctx context.Context, reportText string) (string, error)
}

type ragService struct {
	embeddingService embedding.Service
	vectorStore      vectorstore.Service
	pdfService       pdf.Service
	cfg              *config.RAGConfig
}

func NewRAGService(embeddingService embedding.Service, vectorStore vectorstore.Service, pdfService pdf.Service, cfg *config.RAGConfig) RAG {
	return &ragService{
		embeddingService: embeddingService,
		vectorStore:      vectorStore,
		pdfService:       pdfService,
		cfg:              cfg,
	}
}

func (s *ragService) InitializeGroundTruth(ctx context.Context) error {
	logrus.Info("initializing ground truth documents...")

	err := s.vectorStore.Initialize(ctx)
	if err != nil {
		return fmt.Errorf("failed to initialize vector store: %w", err)
	}

	err = s.ingestJobDescriptions(ctx)
	if err != nil {
		logrus.WithError(err).Warn("failed to ingest job descriptions")
	}

	err = s.ingestDocument(ctx, s.cfg.CaseStudyFile(), vectorstore.DocTypeCaseStudy)
	if err != nil {
		logrus.WithError(err).Warn("failed to ingest case study brief")
	}

	err = s.ingestDocument(ctx, s.cfg.CVRubricFile(), vectorstore.DocTypeCVRubric)
	if err != nil {
		logrus.WithError(err).Warn("failed to ingest cv scoring rubric")
	}

	err = s.ingestDocument(ctx, s.cfg.ProjectRubricFile(), vectorstore.DocTypeProjectRubric)
	if err != nil {
		logrus.WithError(err).Warn("failed to ingest project scoring rubric")
	}

	logrus.Info("ground truth initialization completed")
	return nil
}

func (s *ragService) ingestJobDescriptions(ctx context.Context) error {
	jdPath := filepath.Join(s.cfg.GroundTruthDir(), s.cfg.JobDescSubdir())

	files, err := os.ReadDir(jdPath)
	if err != nil {
		return fmt.Errorf("failed to read job descriptions directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".pdf") {
			continue
		}

		filePath := filepath.Join(jdPath, file.Name())
		err := s.ingestPDFDocument(ctx, filePath, file.Name(), vectorstore.DocTypeJobDescription)
		if err != nil {
			logrus.WithError(err).WithField("file", file.Name()).Warn("failed to ingest job description")
			continue
		}

		logrus.WithField("file", file.Name()).Info("ingested job description")
	}

	return nil
}

func (s *ragService) ingestDocument(ctx context.Context, filename string, docType vectorstore.DocumentType) error {
	filePath := filepath.Join(s.cfg.GroundTruthDir(), filename)
	return s.ingestPDFDocument(ctx, filePath, filename, docType)
}

func (s *ragService) ingestPDFDocument(ctx context.Context, filePath, id string, docType vectorstore.DocumentType) error {
	pdfBytes, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read PDF file: %w", err)
	}

	text, err := s.pdfService.ExtractText(pdfBytes)
	if err != nil {
		return fmt.Errorf("failed to extract text from PDF: %w", err)
	}

	chunks := s.chunkText(text, s.cfg.ChunkSize())

	for i, chunk := range chunks {
		chunkID := fmt.Sprintf("%s_chunk_%d", id, i)

		embedding, err := s.embeddingService.GenerateEmbedding(ctx, chunk)
		if err != nil {
			return fmt.Errorf("failed to generate embedding for chunk %d: %w", i, err)
		}

		err = s.vectorStore.IngestDocumentWithEmbedding(ctx, chunkID, chunk, docType, embedding)
		if err != nil {
			return fmt.Errorf("failed to ingest chunk %d: %w", i, err)
		}
	}

	return nil
}

func (s *ragService) chunkText(text string, chunkSize int) []string {
	words := strings.Fields(text)
	var chunks []string

	for i := 0; i < len(words); i += chunkSize - s.cfg.ChunkOverlap() {
		end := i + chunkSize
		if end > len(words) {
			end = len(words)
		}

		chunk := strings.Join(words[i:end], " ")
		chunks = append(chunks, chunk)

		if end >= len(words) {
			break
		}
	}

	return chunks
}

func (s *ragService) RetrieveContextForCV(ctx context.Context, cvText string) (string, error) {
	cvSnippet := s.getSnippet(cvText, s.cfg.SnippetWordLimit())

	embedding, err := s.embeddingService.GenerateEmbedding(ctx, cvSnippet)
	if err != nil {
		return "", fmt.Errorf("failed to generate embedding for CV: %w", err)
	}

	jobDescDocs, err := s.vectorStore.SearchByType(ctx, embedding, vectorstore.DocTypeJobDescription, s.cfg.SearchLimitJobDesc())
	if err != nil {
		return "", fmt.Errorf("failed to search job descriptions: %w", err)
	}

	rubricDocs, err := s.vectorStore.SearchByType(ctx, embedding, vectorstore.DocTypeCVRubric, s.cfg.SearchLimitCVRubric())
	if err != nil {
		return "", fmt.Errorf("failed to search CV rubric: %w", err)
	}

	var contextBuilder strings.Builder
	contextBuilder.WriteString("=== RELEVANT JOB DESCRIPTION CONTEXT ===\n\n")
	for _, doc := range jobDescDocs {
		contextBuilder.WriteString(doc.Text)
		contextBuilder.WriteString("\n\n")
	}

	contextBuilder.WriteString("=== CV SCORING RUBRIC ===\n\n")
	for _, doc := range rubricDocs {
		contextBuilder.WriteString(doc.Text)
		contextBuilder.WriteString("\n\n")
	}

	return contextBuilder.String(), nil
}

func (s *ragService) RetrieveContextForProject(ctx context.Context, reportText string) (string, error) {
	reportSnippet := s.getSnippet(reportText, s.cfg.SnippetWordLimit())

	embedding, err := s.embeddingService.GenerateEmbedding(ctx, reportSnippet)
	if err != nil {
		return "", fmt.Errorf("failed to generate embedding for report: %w", err)
	}

	caseStudyDocs, err := s.vectorStore.SearchByType(ctx, embedding, vectorstore.DocTypeCaseStudy, s.cfg.SearchLimitCaseStudy())
	if err != nil {
		return "", fmt.Errorf("failed to search case study: %w", err)
	}

	rubricDocs, err := s.vectorStore.SearchByType(ctx, embedding, vectorstore.DocTypeProjectRubric, s.cfg.SearchLimitProjRubric())
	if err != nil {
		return "", fmt.Errorf("failed to search project rubric: %w", err)
	}

	var contextBuilder strings.Builder
	contextBuilder.WriteString("=== CASE STUDY BRIEF CONTEXT ===\n\n")
	for _, doc := range caseStudyDocs {
		contextBuilder.WriteString(doc.Text)
		contextBuilder.WriteString("\n\n")
	}

	contextBuilder.WriteString("=== PROJECT SCORING RUBRIC ===\n\n")
	for _, doc := range rubricDocs {
		contextBuilder.WriteString(doc.Text)
		contextBuilder.WriteString("\n\n")
	}

	return contextBuilder.String(), nil
}

func (s *ragService) getSnippet(text string, wordLimit int) string {
	words := strings.Fields(text)
	if len(words) <= wordLimit {
		return text
	}
	return strings.Join(words[:wordLimit], " ")
}
