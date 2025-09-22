package models

import (
	"time"

	"gorm.io/gorm"
)

// Notice represents a notice/announcement in the system
type Notice struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	Content       string         `json:"content" gorm:"not null"`
	ShowTimeBegin time.Time      `json:"showTimeBegin" gorm:"column:show_time_begin"`
	ShowTimeEnd   time.Time      `json:"showTimeEnd" gorm:"column:show_time_end"`
	Link          string         `json:"link"`
	CreateTime    time.Time      `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	Creator       string         `json:"creator"`
	Status        int            `json:"status" gorm:"default:1"` // 1: active, 0: inactive
	Sort          int            `json:"sort"`
	CreatedAt     time.Time      `json:"-"`
	UpdatedAt     time.Time      `json:"-"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName specifies the table name for Notice model
func (Notice) TableName() string {
	return "notices"
}
