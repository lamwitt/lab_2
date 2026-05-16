package service

import (
	"errors"

	"books-api/internal/dto"
	"books-api/internal/models"
	"books-api/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrAuthorNotFound = errors.New("author not found")

type AuthorService struct {
	repo *repository.AuthorRepository
}

func NewAuthorService(repo *repository.AuthorRepository) *AuthorService {
	return &AuthorService{repo: repo}
}

type PaginatedAuthorsResponse struct {
	Data []models.Author `json:"data"`
	Meta PaginationMeta  `json:"meta"`
}

func (s *AuthorService) GetAll(p *dto.PaginationDTO) (*PaginatedAuthorsResponse, error) {
	result, err := s.repo.FindAll(p)
	if err != nil {
		return nil, err
	}
	return &PaginatedAuthorsResponse{
		Data: result.Authors,
		Meta: PaginationMeta{Total: result.Total, Page: p.Page, Limit: p.Limit, TotalPages: calcTotalPages(result.Total, p.Limit)},
	}, nil
}

func (s *AuthorService) GetByID(id uuid.UUID) (*models.Author, error) {
	author, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAuthorNotFound
		}
		return nil, err
	}
	return author, nil
}

func (s *AuthorService) Create(d *dto.CreateAuthorDTO) (*models.Author, error) {
	author := &models.Author{Name: d.Name, Biography: d.Biography}
	if err := s.repo.Create(author); err != nil {
		return nil, err
	}
	return author, nil
}

func (s *AuthorService) Update(id uuid.UUID, d *dto.UpdateAuthorDTO) (*models.Author, error) {
	author, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	author.Name = d.Name
	author.Biography = d.Biography
	if err := s.repo.Save(author); err != nil {
		return nil, err
	}
	return author, nil
}

func (s *AuthorService) Patch(id uuid.UUID, d *dto.PatchAuthorDTO) (*models.Author, error) {
	author, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if d.Name != nil {
		author.Name = *d.Name
	}
	if d.Biography != nil {
		author.Biography = *d.Biography
	}
	if err := s.repo.Save(author); err != nil {
		return nil, err
	}
	return author, nil
}

func (s *AuthorService) Delete(id uuid.UUID) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
