package dto

import "github.com/google/uuid"

type CreateBookDTO struct {
	Title       string      `json:"title"       binding:"required,min=1,max=255"`
	AuthorName  string      `json:"authorName"  binding:"omitempty,max=255"`
	Description string      `json:"description"`
	Year        int         `json:"year"        binding:"min=0,max=2100"`
	AuthorID    *uuid.UUID  `json:"authorId"`
	PublisherID *uuid.UUID  `json:"publisherId"`
	GenreIDs    []uuid.UUID `json:"genreIds"`
}

type UpdateBookDTO struct {
	Title       string      `json:"title"       binding:"required,min=1,max=255"`
	AuthorName  string      `json:"authorName"  binding:"omitempty,max=255"`
	Description string      `json:"description"`
	Year        int         `json:"year"        binding:"min=0,max=2100"`
	AuthorID    *uuid.UUID  `json:"authorId"`
	PublisherID *uuid.UUID  `json:"publisherId"`
	GenreIDs    []uuid.UUID `json:"genreIds"`
}

type PatchBookDTO struct {
	Title       *string     `json:"title"       binding:"omitempty,min=1,max=255"`
	AuthorName  *string     `json:"authorName"  binding:"omitempty,max=255"`
	Description *string     `json:"description"`
	Year        *int        `json:"year"        binding:"omitempty,min=0,max=2100"`
	AuthorID    *uuid.UUID  `json:"authorId"`
	PublisherID *uuid.UUID  `json:"publisherId"`
	GenreIDs    []uuid.UUID `json:"genreIds"`
}

type PaginationDTO struct {
	Page  int `form:"page"  binding:"min=0"`
	Limit int `form:"limit" binding:"min=0,max=100"`
}

func (p *PaginationDTO) SetDefaults() {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.Limit == 0 {
		p.Limit = 10
	}
}
