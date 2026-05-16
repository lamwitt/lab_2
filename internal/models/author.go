package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Author struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"not null;size:255"                              json:"name"`
	Biography string         `gorm:"type:text"                                      json:"biography"`
	Books     []Book         `gorm:"foreignKey:AuthorID"                            json:"books,omitempty"`
	CreatedAt time.Time      `                                                      json:"createdAt"`
	UpdatedAt time.Time      `                                                      json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index"                                          json:"-"`
}
