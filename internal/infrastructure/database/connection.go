package database

import (
	"evaluator/internal/config"
	"evaluator/internal/model"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func CreateConnection() (*gorm.DB, error) {
	dsn := config.Database().DSN()
	if dsn == "" {
		return nil, fmt.Errorf("database connection dsn not configured")
	}

	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:               dsn,
		DefaultStringSize: 256,
	}), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	err = autoMigrate(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func autoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.File{},
		&model.Job{},
	)

	if err != nil {
		return err
	}

	return nil
}
