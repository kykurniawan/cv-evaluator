package database

import (
	"evaluator/internal/config"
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

	return db, nil
}
