package dtos

import (
	"time"
)

// Notice DTOs
type CreateNoticeRequest struct {
	Content       string    `json:"content" binding:"required"`
	ShowTimeBegin time.Time `json:"showTimeBegin" binding:"required"`
	ShowTimeEnd   time.Time `json:"showTimeEnd" binding:"required"`
	Link          string    `json:"link"`
	Creator       string    `json:"creator" binding:"required"`
	Status        int       `json:"status"`
	Sort          int       `json:"sort"`
}

type UpdateNoticeRequest struct {
	Content       string     `json:"content"`
	ShowTimeBegin *time.Time `json:"showTimeBegin"`
	ShowTimeEnd   *time.Time `json:"showTimeEnd"`
	Link          string     `json:"link"`
	Creator       string     `json:"creator"`
	Status        *int       `json:"status"`
	Sort          *int       `json:"sort"`
}

type NoticeListRequest struct {
	Page   int    `json:"page" form:"page" binding:"omitempty,min=1"`
	Limit  int    `json:"limit" form:"limit" binding:"omitempty,min=1,max=100"`
	Search string `json:"search" form:"search"`
	Status *int   `json:"status" form:"status"`
}
