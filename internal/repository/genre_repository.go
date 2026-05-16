package repository

import (
	"books-api/internal/dto"
	"books-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GenreRepository struct {
	db *gorm.DB
}

func NewGenreRepository(db *gorm.DB) *GenreRepository {
	return &GenreRepository{db: db}
}

type PaginatedGenresResult struct {
	Genres []models.Genre
	Total  int64
}

func (r *GenreRepository) FindAll(p *dto.PaginationDTO) (*PaginatedGenresResult, error) {
	var genres []models.Genre
	var total int64

	offset := (p.Page - 1) * p.Limit

	if err := r.db.Model(&models.Genre{}).Count(&total).Error; err != nil {
		return nil, err
	}

	if err := r.db.Offset(offset).Limit(p.Limit).Find(&genres).Error; err != nil {
		return nil, err
	}

	return &PaginatedGenresResult{Genres: genres, Total: total}, nil
}

func (r *GenreRepository) FindByID(id uuid.UUID) (*models.Genre, error) {
	var genre models.Genre
	if err := r.db.Preload("Books").First(&genre, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &genre, nil
}

func (r *GenreRepository) FindByIDs(ids []uuid.UUID) ([]models.Genre, error) {
	var genres []models.Genre
	if err := r.db.Where("id IN ?", ids).Find(&genres).Error; err != nil {
		return nil, err
	}
	return genres, nil
}

func (r *GenreRepository) Create(genre *models.Genre) error {
	return r.db.Create(genre).Error
}

func (r *GenreRepository) Save(genre *models.Genre) error {
	return r.db.Save(genre).Error
}

func (r *GenreRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Genre{}, "id = ?", id).Error
}
