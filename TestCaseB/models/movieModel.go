package models

import (
	"time"

	"gorm.io/gorm"
)

type Movie struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string         `json:"title" validate:"required,min=2,max=100"`
	Description string         `json:"description" validate:"required,min=5"`
	Duration    string         `json:"duration" validate:"required"`
	Artists     string         `json:"artists" validate:"required"`
	Genres      string         `json:"genres" validate:"required"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}
