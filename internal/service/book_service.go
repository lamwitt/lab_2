package service

import (
	"errors"

	"books-api/internal/dto"
	"books-api/internal/models"
	"books-api/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("book not found")
var ErrConflict = errors.New("book already exists")

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

type BookService struct {
	repo      *repository.BookRepository
	genreRepo *repository.GenreRepository
}

func NewBookService(repo *repository.BookRepository, genreRepo *repository.GenreRepository) *BookService {
	return &BookService{repo: repo, genreRepo: genreRepo}
}

type PaginatedBooksResponse struct {
	Data []models.Book  `json:"data"`
	Meta PaginationMeta `json:"meta"`
}

func (s *BookService) GetAll(p *dto.PaginationDTO) (*PaginatedBooksResponse, error) {
	result, err := s.repo.FindAll(p)
	if err != nil {
		return nil, err
	}
	return &PaginatedBooksResponse{
		Data: result.Books,
		Meta: PaginationMeta{Total: result.Total, Page: p.Page, Limit: p.Limit, TotalPages: calcTotalPages(result.Total, p.Limit)},
	}, nil
}

func (s *BookService) GetByID(id uuid.UUID) (*models.Book, error) {
	book, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return book, nil
}

func (s *BookService) Create(d *dto.CreateBookDTO) (*models.Book, error) {
	book := &models.Book{
		Title:       d.Title,
		AuthorName:  d.AuthorName,
		Description: d.Description,
		Year:        d.Year,
		AuthorID:    d.AuthorID,
		PublisherID: d.PublisherID,
	}

	if len(d.GenreIDs) > 0 {
		genres, err := s.genreRepo.FindByIDs(d.GenreIDs)
		if err != nil {
			return nil, err
		}
		book.Genres = genres
	}

	if err := s.repo.Create(book); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return s.repo.FindByID(book.ID)
}

func (s *BookService) Update(id uuid.UUID, d *dto.UpdateBookDTO) (*models.Book, error) {
	book, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	book.Title = d.Title
	book.AuthorName = d.AuthorName
	book.Description = d.Description
	book.Year = d.Year
	book.AuthorID = d.AuthorID
	book.PublisherID = d.PublisherID

	if err := s.repo.Save(book); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}

	genres, err := s.genreRepo.FindByIDs(d.GenreIDs)
	if err != nil {
		return nil, err
	}
	if err := s.repo.ReplaceGenres(book, genres); err != nil {
		return nil, err
	}

	return s.repo.FindByID(book.ID)
}

func (s *BookService) Patch(id uuid.UUID, d *dto.PatchBookDTO) (*models.Book, error) {
	book, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if d.Title != nil {
		book.Title = *d.Title
	}
	if d.AuthorName != nil {
		book.AuthorName = *d.AuthorName
	}
	if d.Description != nil {
		book.Description = *d.Description
	}
	if d.Year != nil {
		book.Year = *d.Year
	}
	if d.AuthorID != nil {
		book.AuthorID = d.AuthorID
	}
	if d.PublisherID != nil {
		book.PublisherID = d.PublisherID
	}

	if err := s.repo.Save(book); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}

	if d.GenreIDs != nil {
		genres, err := s.genreRepo.FindByIDs(d.GenreIDs)
		if err != nil {
			return nil, err
		}
		if err := s.repo.ReplaceGenres(book, genres); err != nil {
			return nil, err
		}
	}

	return s.repo.FindByID(book.ID)
}

func (s *BookService) Delete(id uuid.UUID) error {
	if _, err := s.GetByID(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
