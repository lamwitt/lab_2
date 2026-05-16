package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Publisher struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"not null;size:255"                              json:"name"`
	Country   string         `gorm:"size:255"                                       json:"country"`
	Books     []Book         `gorm:"foreignKey:PublisherID"                         json:"books,omitempty"`
	CreatedAt time.Time      `                                                      json:"createdAt"`
	UpdatedAt time.Time      `                                                      json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index"                                          json:"-"`
}
