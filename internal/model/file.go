package model

import "gorm.io/gorm"

type FileType string

const (
	FileTypeCV            FileType = "cv"
	FileTypeProjectReport FileType = "project-report"
)

type File struct {
	gorm.Model
	Type FileType `gorm:"column:type;type:varchar(255)"`
	Path string   `gorm:"column:path;type:varchar(255)"`
}
