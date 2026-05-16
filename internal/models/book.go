package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Book struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title       string         `gorm:"not null;size:255"                              json:"title"`
	AuthorName  string         `gorm:"column:author;size:255"                         json:"authorName"`
	Description string         `gorm:"type:text"                                      json:"description"`
	Year        int            `                                                      json:"year"`
	AuthorID    *uuid.UUID     `gorm:"type:uuid"                                      json:"authorId,omitempty"`
	Author      *Author        `gorm:"foreignKey:AuthorID"                            json:"author,omitempty"`
	PublisherID *uuid.UUID     `gorm:"type:uuid"                                      json:"publisherId,omitempty"`
	Publisher   *Publisher     `gorm:"foreignKey:PublisherID"                         json:"publisher,omitempty"`
	Genres      []Genre        `gorm:"many2many:book_genres"                          json:"genres,omitempty"`
	CreatedAt   time.Time      `                                                      json:"createdAt"`
	UpdatedAt   time.Time      `                                                      json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index"                                          json:"-"`
}
