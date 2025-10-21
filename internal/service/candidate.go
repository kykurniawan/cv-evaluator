package service

import (
	"context"
	"database/sql"
	"evaluator/internal/dto"
	"evaluator/internal/infrastructure/storage"
	"evaluator/internal/model"
	"evaluator/internal/repository"
	"fmt"
	"time"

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
}

func NewCandidateService(fileRepository repository.File, jobRepository repository.Job, storageService storage.Service) Candidate {
	return &candidateService{
		fileRepository: fileRepository,
		jobRepository:  jobRepository,
		storageService: storageService,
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

	time.Sleep(3 * time.Second)

	job.CVMatchRate = sql.NullFloat64{Float64: 0.85, Valid: true}
	job.CVFeedback = sql.NullString{String: "Strong technical background with relevant experience in backend development.", Valid: true}
	job.ProjectScore = sql.NullFloat64{Float64: 4.2, Valid: true}
	job.ProjectFeedback = sql.NullString{String: "Good implementation of async processing and clean code structure.", Valid: true}
	job.OverallSummary = sql.NullString{String: "Candidate shows strong potential with solid technical skills and good project execution.", Valid: true}
	job.Status = model.JobStatusCompleted

	err = s.jobRepository.Update(ctx, job)
	if err != nil {
		logrus.WithError(err).WithField("job_id", jobID).Error("failed to update job with results")
		job.Status = model.JobStatusFailed
		s.jobRepository.Update(ctx, job)
		return
	}

	logrus.WithField("job_id", jobID).Info("job completed successfully")
}
