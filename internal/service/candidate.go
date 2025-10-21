package service

import (
	"context"
	"database/sql"
	"evaluator/internal/dto"
	"evaluator/internal/infrastructure/llm"
	"evaluator/internal/infrastructure/pdf"
	"evaluator/internal/infrastructure/storage"
	"evaluator/internal/model"
	"evaluator/internal/repository"
	"fmt"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Candidate interface {
	Upload(ctx context.Context, cvFile, projectReportFile []byte) (*dto.UploadResponse, error)
	Evaluate(ctx context.Context, req *dto.EvaluateRequest) (*dto.EvaluateResponse, error)
	GetResult(ctx context.Context, jobID uint) (*dto.ResultResponse, error)
}

type candidateService struct {
	fileRepository repository.File
	jobRepository  repository.Job
	storageService storage.Service
	llmService     llm.Service
	pdfService     pdf.Service
	ragService     RAG
}

func NewCandidateService(fileRepository repository.File, jobRepository repository.Job, storageService storage.Service, llmService llm.Service, pdfService pdf.Service, ragService RAG) Candidate {
	return &candidateService{
		fileRepository: fileRepository,
		jobRepository:  jobRepository,
		storageService: storageService,
		llmService:     llmService,
		pdfService:     pdfService,
		ragService:     ragService,
	}
}

func (s *candidateService) Upload(ctx context.Context, cvFile, projectReportFile []byte) (*dto.UploadResponse, error) {
	cvFilename := fmt.Sprintf("cv/%s.pdf", uuid.New().String())
	err := s.storageService.Upload(ctx, cvFilename, cvFile)
	if err != nil {
		return nil, fmt.Errorf("failed to upload cv file: %w", err)
	}

	cvFileRecord := &model.File{
		Type: model.FileTypeCV,
		Path: cvFilename,
	}
	err = s.fileRepository.Save(ctx, cvFileRecord)
	if err != nil {
		return nil, fmt.Errorf("failed to save cv file record: %w", err)
	}

	projectReportFilename := fmt.Sprintf("project-report/%s.pdf", uuid.New().String())
	err = s.storageService.Upload(ctx, projectReportFilename, projectReportFile)
	if err != nil {
		return nil, fmt.Errorf("failed to upload project report file: %w", err)
	}

	projectReportFileRecord := &model.File{
		Type: model.FileTypeProjectReport,
		Path: projectReportFilename,
	}
	err = s.fileRepository.Save(ctx, projectReportFileRecord)
	if err != nil {
		return nil, fmt.Errorf("failed to save project report file record: %w", err)
	}

	return &dto.UploadResponse{
		CVFileID:            cvFileRecord.ID,
		ProjectReportFileID: projectReportFileRecord.ID,
	}, nil
}

func (s *candidateService) Evaluate(ctx context.Context, req *dto.EvaluateRequest) (*dto.EvaluateResponse, error) {
	job := &model.Job{
		Status:              model.JobStatusQueued,
		CVFileID:            req.CVFileID,
		ProjectReportFileID: req.ProjectReportFileID,
		JobTitle:            req.JobTitle,
	}

	err := s.jobRepository.Save(ctx, job)
	if err != nil {
		return nil, fmt.Errorf("failed to create job: %w", err)
	}

	go s.processEvaluation(job.ID)

	return &dto.EvaluateResponse{
		ID:     job.ID,
		Status: string(model.JobStatusQueued),
	}, nil
}

func (s *candidateService) GetResult(ctx context.Context, jobID uint) (*dto.ResultResponse, error) {
	job, err := s.jobRepository.GetByID(ctx, jobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	response := &dto.ResultResponse{
		ID:     job.ID,
		Status: string(job.Status),
	}

	if job.Status == model.JobStatusCompleted {
		response.Result = &dto.ResultDetail{
			CVMatchRate:     job.CVMatchRate.Float64,
			CVFeedback:      job.CVFeedback.String,
			ProjectScore:    job.ProjectScore.Float64,
			ProjectFeedback: job.ProjectFeedback.String,
			OverallSummary:  job.OverallSummary.String,
		}
	}

	return response, nil
}

func (s *candidateService) processEvaluation(jobID uint) {
	ctx := context.Background()

	job, err := s.jobRepository.GetByID(ctx, jobID)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to get job for processing")
		return
	}

	job.Status = model.JobStatusProcessing
	err = s.jobRepository.Update(ctx, job)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to update job status to processing")
		return
	}

	cvFile, err := s.fileRepository.GetByID(ctx, job.CVFileID)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to get CV file")
		s.markJobAsFailed(ctx, job)
		return
	}

	projectFile, err := s.fileRepository.GetByID(ctx, job.ProjectReportFileID)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to get project report file")
		s.markJobAsFailed(ctx, job)
		return
	}

	cvBytes, err := s.storageService.Get(ctx, cvFile.Path)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to get CV from storage")
		s.markJobAsFailed(ctx, job)
		return
	}

	projectBytes, err := s.storageService.Get(ctx, projectFile.Path)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to get project report from storage")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.Info("extracting cv file")
	cvText, err := s.pdfService.ExtractText(cvBytes)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to extract text from CV")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.Info("extracting project report file")
	projectText, err := s.pdfService.ExtractText(projectBytes)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to extract text from project report")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.Info("retrieving context for CV evaluation")
	cvContext, err := s.ragService.RetrieveContextForCV(ctx, cvText)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to retrieve context for CV")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.Info("evaluating cv")
	cvMatchRate, cvFeedback, err := s.llmService.EvaluateCV(ctx, cvText, job.JobTitle, cvContext)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to evaluate CV")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.Info("retrieving context for project evaluation")
	projectContext, err := s.ragService.RetrieveContextForProject(ctx, projectText)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to retrieve context for project")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.Info("evaluating project report")
	projectScore, projectFeedback, err := s.llmService.EvaluateProject(ctx, projectText, job.JobTitle, projectContext)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to evaluate project")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.Info("synthesizing results to get overall summary")
	overallSummary, err := s.llmService.Synthesize(ctx, cvMatchRate, cvFeedback, projectScore, projectFeedback, job.JobTitle)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to synthesize results")
		s.markJobAsFailed(ctx, job)
		return
	}

	job.CVMatchRate = sql.NullFloat64{Float64: cvMatchRate, Valid: true}
	job.CVFeedback = sql.NullString{String: cvFeedback, Valid: true}
	job.ProjectScore = sql.NullFloat64{Float64: projectScore, Valid: true}
	job.ProjectFeedback = sql.NullString{String: projectFeedback, Valid: true}
	job.OverallSummary = sql.NullString{String: overallSummary, Valid: true}
	job.Status = model.JobStatusCompleted

	err = s.jobRepository.Update(ctx, job)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to update job with results")
		s.markJobAsFailed(ctx, job)
		return
	}

	logrus.WithField("job_id", jobID).Info("job completed successfully")
}

func (s *candidateService) markJobAsFailed(ctx context.Context, job *model.Job) {
	job.Status = model.JobStatusFailed
	s.jobRepository.Update(ctx, job)
}
