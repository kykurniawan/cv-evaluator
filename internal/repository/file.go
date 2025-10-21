package repository

import (
	"context"
	"evaluator/internal/model"

	"gorm.io/gorm"
)

type File interface {
	Save(ctx context.Context, file *model.File) error
	GetByID(ctx context.Context, id uint) (*model.File, error)
}

type fileRepository struct {
	db *gorm.DB
}

func NewFileRepository(db *gorm.DB) File {
	return &fileRepository{
		db: db,
	}
}

func (r *fileRepository) Save(ctx context.Context, file *model.File) error {
	return r.db.WithContext(ctx).Model(&model.File{}).Save(file).Error
}

func (r *fileRepository) GetByID(ctx context.Context, id uint) (*model.File, error) {
	var file model.File
	err := r.db.WithContext(ctx).First(&file, id).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}
