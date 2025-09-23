package dtos

import (
	"time"
)

// Advertisement DTOs
type CreateAdvertisementRequest struct {
	Name          string    `json:"name" binding:"required"`
	PicURL        string    `json:"picUrl" binding:"required"`
	ShowTimeBegin time.Time `json:"showTimeBegin" binding:"required"`
	ShowTimeEnd   time.Time `json:"showTimeEnd" binding:"required"`
	Creator       string    `json:"creator" binding:"required"`
	Status        int       `json:"status"`
	Sort          int       `json:"sort"`
	Type          string    `json:"type" binding:"required"`
	Link          string    `json:"link"`
	Tags          *string   `json:"tags"`
	Infos         *string   `json:"infos"`
	Category      *string   `json:"category"`
	Rating        *int      `json:"rating"`
	DownloadCount *int      `json:"downloadCount"`
	Description   *string   `json:"description"`
	AllSort       int       `json:"allSort"`
}

type UpdateAdvertisementRequest struct {
	Name          string     `json:"name"`
	PicURL        string     `json:"picUrl"`
	ShowTimeBegin *time.Time `json:"showTimeBegin"`
	ShowTimeEnd   *time.Time `json:"showTimeEnd"`
	Creator       string     `json:"creator"`
	Status        *int       `json:"status"`
	Sort          *int       `json:"sort"`
	Type          string     `json:"type"`
	Link          string     `json:"link"`
	Tags          *string    `json:"tags"`
	Infos         *string    `json:"infos"`
	Category      *string    `json:"category"`
	Rating        *int       `json:"rating"`
	DownloadCount *int       `json:"downloadCount"`
	Description   *string    `json:"description"`
	AllSort       *int       `json:"allSort"`
}

type AdvertisementListRequest struct {
	Page     int     `json:"page" form:"page" binding:"omitempty,min=1"`
	Limit    int     `json:"limit" form:"limit" binding:"omitempty,min=1,max=100"`
	Search   string  `json:"search" form:"search"`
	Type     string  `json:"type" form:"type"`
	Status   *int    `json:"status" form:"status"`
	Category *string `json:"category" form:"category"`
}
