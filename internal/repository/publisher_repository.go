package repository

import (
	"books-api/internal/dto"
	"books-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PublisherRepository struct {
	db *gorm.DB
}

func NewPublisherRepository(db *gorm.DB) *PublisherRepository {
	return &PublisherRepository{db: db}
}

type PaginatedPublishersResult struct {
	Publishers []models.Publisher
	Total      int64
}

func (r *PublisherRepository) FindAll(p *dto.PaginationDTO) (*PaginatedPublishersResult, error) {
	var publishers []models.Publisher
	var total int64

	offset := (p.Page - 1) * p.Limit

	if err := r.db.Model(&models.Publisher{}).Count(&total).Error; err != nil {
		return nil, err
	}

	if err := r.db.Offset(offset).Limit(p.Limit).Find(&publishers).Error; err != nil {
		return nil, err
	}

	return &PaginatedPublishersResult{Publishers: publishers, Total: total}, nil
}

func (r *PublisherRepository) FindByID(id uuid.UUID) (*models.Publisher, error) {
	var publisher models.Publisher
	if err := r.db.Preload("Books").First(&publisher, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &publisher, nil
}

func (r *PublisherRepository) Create(publisher *models.Publisher) error {
	return r.db.Create(publisher).Error
}

func (r *PublisherRepository) Save(publisher *models.Publisher) error {
	return r.db.Save(publisher).Error
}

func (r *PublisherRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Publisher{}, "id = ?", id).Error
}
