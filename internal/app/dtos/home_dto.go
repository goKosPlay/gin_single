package dtos

import (
	models2 "gin_me/internal/app/models"
)

// HomeResponse represents the complete home page response
type HomeResponse struct {
	Advs       []models2.AdvertisementGroup `json:"advs"`
	Categories []models2.Category           `json:"categories"`
	Contacts   []models2.Contact            `json:"contacts"`
	Notices    []models2.Notice             `json:"notices"`
	Background models2.Background           `json:"background"`
}
