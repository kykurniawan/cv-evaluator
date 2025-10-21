package repository

import (
	"context"
	"evaluator/internal/model"

	"gorm.io/gorm"
)

type File interface {
	Save(ctx context.Context, file *model.File) error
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
