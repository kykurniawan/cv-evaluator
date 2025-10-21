package model

import (
	"database/sql"

	"gorm.io/gorm"
)

type JobStatus string

const (
	JobStatusQueued     JobStatus = "queued"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
)

type Job struct {
	gorm.Model
	Status JobStatus `gorm:"column:status;type:varchar(50)"`

	CVFileID            uint   `gorm:"column:cv_file_id"`
	ProjectReportFileID uint   `gorm:"column:project_report_file_id"`
	JobTitle            string `gorm:"column:job_title;type:varchar(255)"`

	CVMatchRate     sql.NullFloat64 `gorm:"column:cv_match_rate"`
	CVFeedback      sql.NullString  `gorm:"column:cv_feedback;type:text"`
	ProjectScore    sql.NullFloat64 `gorm:"column:project_score"`
	ProjectFeedback sql.NullString  `gorm:"column:project_feedback;type:text"`
	OverallSummary  sql.NullString  `gorm:"column:overall_summary;type:text"`

	CVFile            File `gorm:"foreignKey:CVFileID"`
	ProjectReportFile File `gorm:"foreignKey:ProjectReportFileID"`
}
