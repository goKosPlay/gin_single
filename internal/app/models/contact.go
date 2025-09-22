package models

import (
	"time"

	"gorm.io/gorm"
)

// Contact represents a contact information in the system
type Contact struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Link      string         `json:"link"`
	PicURL    string         `json:"picUrl" gorm:"column:pic_url"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName specifies the table name for Contact model
func (Contact) TableName() string {
	return "contacts"
}
