package service

import (
	"errors"
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/internal/app/repositories"
	"gin_me/pkg/utils"
)

type AdvertisementService interface {
	GetAllAdvertisements(req *dtos.AdvertisementListRequest) ([]models.Advertisement, int64, error)
	GetAdvertisementByID(id uint) (*models.Advertisement, error)
	CreateAdvertisement(req *dtos.CreateAdvertisementRequest) (*models.Advertisement, error)
	UpdateAdvertisement(id uint, req *dtos.UpdateAdvertisementRequest) (*models.Advertisement, error)
	DeleteAdvertisement(id uint) error
}

type advertisementService struct {
	adRepo repositories.AdvertisementRepository
}

func NewAdvertisementService(adRepo repositories.AdvertisementRepository) AdvertisementService {
	return &advertisementService{
		adRepo: adRepo,
	}
}

func (s *advertisementService) GetAllAdvertisements(req *dtos.AdvertisementListRequest) ([]models.Advertisement, int64, error) {
	// Apply default values and validation
	if req.Page < 1 {
		req.Page = utils.DefaultPage
	}

	if req.Limit < 1 || req.Limit > utils.MaxLimit {
		req.Limit = utils.DefaultLimit
	}

	return s.adRepo.GetAllAdvertisements(req)
}

func (s *advertisementService) GetAdvertisementByID(id uint) (*models.Advertisement, error) {
	return s.adRepo.GetAdvertisementByID(id)
}

func (s *advertisementService) CreateAdvertisement(req *dtos.CreateAdvertisementRequest) (*models.Advertisement, error) {
	advertisement := &models.Advertisement{
		Name:          req.Name,
		PicURL:        req.PicURL,
		ShowTimeBegin: req.ShowTimeBegin,
		ShowTimeEnd:   req.ShowTimeEnd,
		Creator:       req.Creator,
		Status:        req.Status,
		Sort:          req.Sort,
		Type:          req.Type,
		Link:          req.Link,
		Tags:          req.Tags,
		Infos:         req.Infos,
		Category:      req.Category,
		Rating:        req.Rating,
		DownloadCount: req.DownloadCount,
		Description:   req.Description,
		AllSort:       req.AllSort,
	}

	if advertisement.Status == 0 {
		advertisement.Status = 1 // Default to active
	}

	err := s.adRepo.CreateAdvertisement(advertisement)
	if err != nil {
		return nil, err
	}

	return advertisement, nil
}

func (s *advertisementService) UpdateAdvertisement(id uint, req *dtos.UpdateAdvertisementRequest) (*models.Advertisement, error) {
	// Check if advertisement exists
	advertisement, err := s.adRepo.GetAdvertisementByID(id)
	if err != nil {
		return nil, errors.New("advertisement not found")
	}

	// Update fields if they are provided in the request
	if req.Name != "" {
		advertisement.Name = req.Name
	}
	if req.Type != "" {
		advertisement.Type = req.Type
	}
	if req.Category != nil {
		category := *req.Category
		advertisement.Category = &category
	}
	if req.PicURL != "" {
		advertisement.PicURL = req.PicURL
	}
	if req.ShowTimeBegin != nil {
		advertisement.ShowTimeBegin = *req.ShowTimeBegin
	}
	if req.ShowTimeEnd != nil {
		advertisement.ShowTimeEnd = *req.ShowTimeEnd
	}
	if req.Creator != "" {
		advertisement.Creator = req.Creator
	}
	if req.Status != nil {
		advertisement.Status = *req.Status
	}
	if req.Sort != nil {
		advertisement.Sort = *req.Sort
	}
	if req.Link != "" {
		advertisement.Link = req.Link
	}
	if req.Tags != nil {
		advertisement.Tags = req.Tags
	}
	if req.Infos != nil {
		advertisement.Infos = req.Infos
	}
	if req.Rating != nil {
		rating := *req.Rating
		advertisement.Rating = &rating
	}
	if req.DownloadCount != nil {
		downloadCount := *req.DownloadCount
		advertisement.DownloadCount = &downloadCount
	}
	if req.Description != nil {
		description := *req.Description
		advertisement.Description = &description
	}
	if req.AllSort != nil {
		advertisement.AllSort = *req.AllSort
	}

	// Update the advertisement in the database
	err = s.adRepo.UpdateAdvertisement(id, advertisement)
	if err != nil {
		return nil, err
	}

	// Return the updated advertisement
	return s.adRepo.GetAdvertisementByID(id)
}

func (s *advertisementService) DeleteAdvertisement(id uint) error {
	// Check if advertisement exists
	_, err := s.adRepo.GetAdvertisementByID(id)
	if err != nil {
		return errors.New("advertisement not found")
	}

	return s.adRepo.DeleteAdvertisement(id)
}
