package db

import (
	"fmt"
	"github.com/danonnka/file-ingester/internal/logger"

	"github.com/danonnka/file-ingester/internal/db_parsers/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// InitPostgres инициализирует подключение к PostgreSQL
func InitPostgres(host, port, user, password, dbname string) (*gorm.DB, error) {
	// Строка подключения
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		host, port, user, password, dbname,
	)

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	if err := database.AutoMigrate(
		&model.IronMaterial{}, // таблица iron_materials
		&model.AllMaterial{},  // таблица all_materials
	); err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}

	logger.Info("successfully connected to PostgreSQL")
	return database, nil
}
