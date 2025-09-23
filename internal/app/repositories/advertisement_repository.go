package repositories

import (
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/pkg/utils"
	"time"

	"gorm.io/gorm"
)

type AdvertisementRepository interface {
	GetActiveAdvertisements() ([]models.Advertisement, error)
	GetAdvertisementsByType(advType string) ([]models.Advertisement, error)
	GetAllAdvertisements(req *dtos.AdvertisementListRequest) ([]models.Advertisement, int64, error)
	GetAdvertisementByID(id uint) (*models.Advertisement, error)
	CreateAdvertisement(advertisement *models.Advertisement) error
	UpdateAdvertisement(id uint, advertisement *models.Advertisement) error
	DeleteAdvertisement(id uint) error
}

type advertisementRepository struct {
	*BaseRepository
}

func NewAdvertisementRepository(*gorm.DB) AdvertisementRepository {
	return &advertisementRepository{
		BaseRepository: NewBaseRepository(utils.GetDB()),
	}
}

func (r *advertisementRepository) GetActiveAdvertisements() ([]models.Advertisement, error) {
	var advertisements []models.Advertisement
	now := time.Now()

	err := r.db.Where("status = ? AND show_time_begin <= ? AND show_time_end >= ?", 1, now, now).
		Order("all_sort DESC").
		Find(&advertisements).Error

	return advertisements, err
}

func (r *advertisementRepository) GetAdvertisementsByType(advType string) ([]models.Advertisement, error) {
	var advertisements []models.Advertisement
	now := time.Now()

	err := r.db.Where("status = ? AND type = ? AND show_time_begin <= ? AND show_time_end >= ?", 1, advType, now, now).
		Order("sort DESC").
		Find(&advertisements).Error

	return advertisements, err
}

func (r *advertisementRepository) GetAllAdvertisements(req *dtos.AdvertisementListRequest) ([]models.Advertisement, int64, error) {
	var advertisements []models.Advertisement
	var total int64

	query := r.db.Model(&models.Advertisement{})

	// Apply filters
	if req.Search != "" {
		query = query.Where("name LIKE ?", "%"+req.Search+"%")
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}
	if req.Category != nil {
		query = query.Where("category = ?", *req.Category)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (req.Page - 1) * req.Limit
	err := query.Order("all_sort DESC").
		Offset(offset).
		Limit(req.Limit).
		Find(&advertisements).Error

	return advertisements, total, err
}

func (r *advertisementRepository) GetAdvertisementByID(id uint) (*models.Advertisement, error) {
	var advertisement models.Advertisement
	err := r.db.First(&advertisement, id).Error
	if err != nil {
		return nil, err
	}
	return &advertisement, nil
}

func (r *advertisementRepository) CreateAdvertisement(advertisement *models.Advertisement) error {
	return r.db.Create(advertisement).Error
}

func (r *advertisementRepository) UpdateAdvertisement(id uint, advertisement *models.Advertisement) error {
	return r.db.Where("id = ?", id).Updates(advertisement).Error
}

func (r *advertisementRepository) DeleteAdvertisement(id uint) error {
	return r.db.Delete(&models.Advertisement{}, id).Error
}
