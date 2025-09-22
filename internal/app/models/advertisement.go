package models

import (
	"time"

	"gorm.io/gorm"
)

// Advertisement represents an advertisement in the system
type Advertisement struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	Name          string         `json:"name" gorm:"not null"`
	PicURL        string         `json:"picUrl" gorm:"column:pic_url"`
	ShowTimeBegin time.Time      `json:"showTimeBegin" gorm:"column:show_time_begin"`
	ShowTimeEnd   time.Time      `json:"showTimeEnd" gorm:"column:show_time_end"`
	CreateTime    time.Time      `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	Creator       string         `json:"creator"`
	Status        int            `json:"status" gorm:"default:1"` // 1: active, 0: inactive
	Sort          int            `json:"sort"`
	Type          string         `json:"type"` // 图标广告, 顶飘广告, banner位, 横幅广告, 炮台广告, 底飘广告, 弹窗广告
	Link          string         `json:"link"`
	Tags          *string        `json:"tags"`
	Infos         *string        `json:"infos"`
	Category      *string        `json:"category"`
	Rating        *int           `json:"rating"`
	DownloadCount *int           `json:"downloadCount" gorm:"column:download_count"`
	Description   *string        `json:"description"`
	AllSort       int            `json:"allSort" gorm:"column:all_sort"`
	CreatedAt     time.Time      `json:"-"`
	UpdatedAt     time.Time      `json:"-"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName specifies the table name for Advertisement model
func (Advertisement) TableName() string {
	return "advertisements"
}

// AdvertisementGroup represents grouped advertisements by type
type AdvertisementGroup struct {
	AdvType string          `json:"advType"`
	AdvList []Advertisement `json:"advList"`
}
