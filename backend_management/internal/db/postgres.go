package db

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"myproject/internal/config"
	"myproject/internal/models"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	database, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := database.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := database.AutoMigrate(&models.MigrationLog{}, &models.User{}, &models.Task{}); err != nil {
		log.Printf("[migration] auto migrate gagal: %v", err)
		return nil, err
	}

	log.Println("[migration] auto migrate migration_logs, users, tasks berhasil")
	if err := database.Create(&models.MigrationLog{
		Name:   "auto-migrate",
		Status: "success",
		Detail: "Auto migrate untuk migration_logs, users, dan tasks berhasil dijalankan",
	}).Error; err != nil {
		log.Printf("[migration] gagal menyimpan log migrasi: %v", err)
	}

	return database, nil
}

func Close(database *gorm.DB) error {
	sqlDB, err := database.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
