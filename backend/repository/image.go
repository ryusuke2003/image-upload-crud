package repository

import (
	"example.com/image-crud/backend/internal/model"
	"gorm.io/gorm"
)

type ImageRepository struct {
	db *gorm.DB
}

func NewImageRepository(db *gorm.DB) *ImageRepository {
	return &ImageRepository{db: db}
}

func (r *ImageRepository) Create(image *model.Image) error {
	return r.db.Create(image).Error
}

func (r *ImageRepository) FindAll(images *[]model.Image) error {
	return r.db.Order("created_at desc").Find(images).Error
}

func (r *ImageRepository) FindByID(id uint, image *model.Image) error {
	return r.db.First(image, id).Error
}
