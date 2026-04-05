package db

import (
	"log/slog"

	"go-batch/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	slog.Info("Running AutoMigration")
	err = db.AutoMigrate(&models.TransferRecord{})
	if err != nil {
		return nil, err
	}

	return db, nil
}
