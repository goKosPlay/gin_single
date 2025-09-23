package repositories

import (
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/pkg/utils"

	"gorm.io/gorm"
)

type BackgroundRepository interface {
	GetBackground() (*models.Background, error)
	GetAllBackgrounds(req *dtos.BackgroundListRequest) ([]models.Background, int64, error)
	UpdateBackground(background *models.Background) error
}

type backgroundRepository struct {
	*BaseRepository
}

func NewBackgroundRepository(*gorm.DB) BackgroundRepository {
	return &backgroundRepository{
		BaseRepository: NewBaseRepository(utils.GetDB()),
	}
}

func (r *backgroundRepository) GetBackground() (*models.Background, error) {
	var background models.Background
	err := r.db.FirstOrCreate(&background, models.Background{ID: 1}).Error
	if err != nil {
		return nil, err
	}

	// If it's a new record, save it with default values
	if background.ID == 1 && background.CreatedAt.IsZero() {
		background = models.Background{
			ID: 1,
			// Set default values here if needed
		}
		if err := r.db.Create(&background).Error; err != nil {
			return nil, err
		}
	}

	return &background, nil
}

func (r *backgroundRepository) GetAllBackgrounds(req *dtos.BackgroundListRequest) ([]models.Background, int64, error) {
	var backgrounds []models.Background
	var total int64

	// Count total records
	err := r.db.Model(&models.Background{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated records
	offset := (req.Page - 1) * req.Limit
	err = r.db.Offset(offset).Limit(req.Limit).Find(&backgrounds).Error
	if err != nil {
		return nil, 0, err
	}

	return backgrounds, total, nil
}

func (r *backgroundRepository) UpdateBackground(background *models.Background) error {
	return r.db.Model(&models.Background{}).Where("id = ?", 1).Updates(background).Error
}
