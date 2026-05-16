package service

import (
	"errors"

	"books-api/internal/dto"
	"books-api/internal/models"
	"books-api/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrGenreNotFound = errors.New("genre not found")

type GenreService struct {
	repo *repository.GenreRepository
}

func NewGenreService(repo *repository.GenreRepository) *GenreService {
	return &GenreService{repo: repo}
}

type PaginatedGenresResponse struct {
	Data []models.Genre `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

func (s *GenreService) GetAll(p *dto.PaginationDTO) (*PaginatedGenresResponse, error) {
	result, err := s.repo.FindAll(p)
	if err != nil {
		return nil, err
	}
	return &PaginatedGenresResponse{
		Data: result.Genres,
		Meta: PaginationMeta{Total: result.Total, Page: p.Page, Limit: p.Limit, TotalPages: calcTotalPages(result.Total, p.Limit)},
	}, nil
}

func (s *GenreService) GetByID(id uuid.UUID) (*models.Genre, error) {
	genre, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGenreNotFound
		}
		return nil, err
	}
	return genre, nil
}

func (s *GenreService) Create(d *dto.CreateGenreDTO) (*models.Genre, error) {
	genre := &models.Genre{Name: d.Name, Description: d.Description}
	if err := s.repo.Create(genre); err != nil {
		return nil, err
	}
	return genre, nil
}

func (s *GenreService) Update(id uuid.UUID, d *dto.UpdateGenreDTO) (*models.Genre, error) {
	genre, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	genre.Name = d.Name
	genre.Description = d.Description
	if err := s.repo.Save(genre); err != nil {
		return nil, err
	}
	return genre, nil
}

func (s *GenreService) Patch(id uuid.UUID, d *dto.PatchGenreDTO) (*models.Genre, error) {
	genre, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if d.Name != nil {
		genre.Name = *d.Name
	}
	if d.Description != nil {
		genre.Description = *d.Description
	}
	if err := s.repo.Save(genre); err != nil {
		return nil, err
	}
	return genre, nil
}

func (s *GenreService) Delete(id uuid.UUID) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
