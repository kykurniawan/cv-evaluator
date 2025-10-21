package service

import (
	"evaluator/internal/infrastructure/storage"
	"evaluator/internal/repository"
)

type Candidate interface{}

type candidateService struct {
	fileRepository repository.File
	storageService storage.Service
}

func NewCandidateService(fileRepository repository.File, storageService storage.Service) Candidate {
	return &candidateService{
		fileRepository: fileRepository,
		storageService: storageService,
	}
}
