package repository

import (
	"books-api/internal/dto"
	"books-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuthorRepository struct {
	db *gorm.DB
}

func NewAuthorRepository(db *gorm.DB) *AuthorRepository {
	return &AuthorRepository{db: db}
}

type PaginatedAuthorsResult struct {
	Authors []models.Author
	Total   int64
}

func (r *AuthorRepository) FindAll(p *dto.PaginationDTO) (*PaginatedAuthorsResult, error) {
	var authors []models.Author
	var total int64

	offset := (p.Page - 1) * p.Limit

	if err := r.db.Model(&models.Author{}).Count(&total).Error; err != nil {
		return nil, err
	}

	if err := r.db.Offset(offset).Limit(p.Limit).Find(&authors).Error; err != nil {
		return nil, err
	}

	return &PaginatedAuthorsResult{Authors: authors, Total: total}, nil
}

func (r *AuthorRepository) FindByID(id uuid.UUID) (*models.Author, error) {
	var author models.Author
	if err := r.db.Preload("Books").First(&author, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *AuthorRepository) Create(author *models.Author) error {
	return r.db.Create(author).Error
}

func (r *AuthorRepository) Save(author *models.Author) error {
	return r.db.Save(author).Error
}

func (r *AuthorRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Author{}, "id = ?", id).Error
}
