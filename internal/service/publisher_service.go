package service

import (
	"errors"

	"books-api/internal/dto"
	"books-api/internal/models"
	"books-api/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrPublisherNotFound = errors.New("publisher not found")

type PublisherService struct {
	repo *repository.PublisherRepository
}

func NewPublisherService(repo *repository.PublisherRepository) *PublisherService {
	return &PublisherService{repo: repo}
}

type PaginatedPublishersResponse struct {
	Data []models.Publisher `json:"data"`
	Meta PaginationMeta     `json:"meta"`
}

func (s *PublisherService) GetAll(p *dto.PaginationDTO) (*PaginatedPublishersResponse, error) {
	result, err := s.repo.FindAll(p)
	if err != nil {
		return nil, err
	}
	return &PaginatedPublishersResponse{
		Data: result.Publishers,
		Meta: PaginationMeta{Total: result.Total, Page: p.Page, Limit: p.Limit, TotalPages: calcTotalPages(result.Total, p.Limit)},
	}, nil
}

func (s *PublisherService) GetByID(id uuid.UUID) (*models.Publisher, error) {
	publisher, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPublisherNotFound
		}
		return nil, err
	}
	return publisher, nil
}

func (s *PublisherService) Create(d *dto.CreatePublisherDTO) (*models.Publisher, error) {
	publisher := &models.Publisher{Name: d.Name, Country: d.Country}
	if err := s.repo.Create(publisher); err != nil {
		return nil, err
	}
	return publisher, nil
}

func (s *PublisherService) Update(id uuid.UUID, d *dto.UpdatePublisherDTO) (*models.Publisher, error) {
	publisher, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	publisher.Name = d.Name
	publisher.Country = d.Country
	if err := s.repo.Save(publisher); err != nil {
		return nil, err
	}
	return publisher, nil
}

func (s *PublisherService) Patch(id uuid.UUID, d *dto.PatchPublisherDTO) (*models.Publisher, error) {
	publisher, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	if d.Name != nil {
		publisher.Name = *d.Name
	}
	if d.Country != nil {
		publisher.Country = *d.Country
	}
	if err := s.repo.Save(publisher); err != nil {
		return nil, err
	}
	return publisher, nil
}

func (s *PublisherService) Delete(id uuid.UUID) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
