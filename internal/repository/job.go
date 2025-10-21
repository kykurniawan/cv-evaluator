package repository

import (
	"context"
	"evaluator/internal/model"

	"gorm.io/gorm"
)

type Job interface {
	Save(ctx context.Context, job *model.Job) error
	GetByID(ctx context.Context, id uint) (*model.Job, error)
	Update(ctx context.Context, job *model.Job) error
}

type jobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) Job {
	return &jobRepository{
		db: db,
	}
}

func (r *jobRepository) Save(ctx context.Context, job *model.Job) error {
	return r.db.WithContext(ctx).Create(job).Error
}

func (r *jobRepository) GetByID(ctx context.Context, id uint) (*model.Job, error) {
	var job model.Job
	err := r.db.WithContext(ctx).First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) Update(ctx context.Context, job *model.Job) error {
	return r.db.WithContext(ctx).Save(job).Error
}
