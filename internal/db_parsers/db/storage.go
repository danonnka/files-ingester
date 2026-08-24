package db

import (
	"github.com/danonnka/file-ingester/internal/db_parsers/model"
	"gorm.io/gorm"
)

type Storage interface {
	SaveIron(material *model.IronMaterial) error // для iron_materials
	SaveAll(material *model.AllMaterial) error   // для all_materials
}

type GormStorage struct {
	db *gorm.DB
}

func NewGormStorage(db *gorm.DB) *GormStorage {
	return &GormStorage{db: db}
}

func (s *GormStorage) SaveAll(material *model.AllMaterial) error {
	return s.db.Create(material).Error // ← сохраняет в таблицу all_materials
}

func (s *GormStorage) SaveIron(material *model.IronMaterial) error {
	return s.db.Create(material).Error // ← сохраняет в таблицу iron_materials
}
