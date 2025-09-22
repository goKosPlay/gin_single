package models

import (
	"time"

	"gorm.io/gorm"
)

// Background represents background settings in the system
type Background struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	LeftBackground  *string        `json:"leftBackground" gorm:"column:left_background"`
	RightBackground *string        `json:"rightBackground" gorm:"column:right_background"`
	CreatedAt       time.Time      `json:"-"`
	UpdatedAt       time.Time      `json:"-"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName specifies the table name for Background model
func (Background) TableName() string {
	return "backgrounds"
}
