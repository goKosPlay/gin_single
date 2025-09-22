package service

import (
	"gin_me/internal/app/dto"
	"gin_me/internal/app/models"
	"gin_me/internal/app/repository"
)

type BackgroundService interface {
	GetBackground() (*models.Background, error)
	GetAllBackgrounds(req *dto.BackgroundListRequest) ([]models.Background, int64, error)
	UpdateBackground(req *dto.UpdateBackgroundRequest) (*models.Background, error)
}

type backgroundService struct {
	backgroundRepo repository.BackgroundRepository
}

func NewBackgroundService(backgroundRepo repository.BackgroundRepository) BackgroundService {
	return &backgroundService{
		backgroundRepo: backgroundRepo,
	}
}

func (s *backgroundService) GetBackground() (*models.Background, error) {
	return s.backgroundRepo.GetBackground()
}

func (s *backgroundService) GetAllBackgrounds(req *dto.BackgroundListRequest) ([]models.Background, int64, error) {
	return s.backgroundRepo.GetAllBackgrounds(req)
}

func (s *backgroundService) UpdateBackground(req *dto.UpdateBackgroundRequest) (*models.Background, error) {
	updateData := &models.Background{
		LeftBackground:  req.LeftBackground,
		RightBackground: req.RightBackground,
	}

	err := s.backgroundRepo.UpdateBackground(updateData)
	if err != nil {
		return nil, err
	}

	return s.backgroundRepo.GetBackground()
}
