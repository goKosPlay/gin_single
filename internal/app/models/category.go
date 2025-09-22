package models

import (
	"time"

	"gorm.io/gorm"
)

// Category represents a category in the system
type Category struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Sort      int            `json:"sort"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName specifies the table name for Category model
func (Category) TableName() string {
	return "categories"
}
