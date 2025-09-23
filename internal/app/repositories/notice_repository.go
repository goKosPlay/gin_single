package repositories

import (
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/pkg/utils"
	"time"

	"gorm.io/gorm"
)

type NoticeRepository interface {
	GetActiveNotices() ([]models.Notice, error)
	GetAllNotices(req *dtos.NoticeListRequest) ([]models.Notice, int64, error)
	GetNoticeByID(id uint) (*models.Notice, error)
	CreateNotice(notice *models.Notice) error
	UpdateNotice(id uint, notice *models.Notice) error
	DeleteNotice(id uint) error
}

type noticeRepository struct {
	*BaseRepository
}

func NewNoticeRepository(*gorm.DB) NoticeRepository {
	return &noticeRepository{
		BaseRepository: NewBaseRepository(utils.GetDB()),
	}
}

func (r *noticeRepository) GetActiveNotices() ([]models.Notice, error) {
	var notices []models.Notice
	now := time.Now()

	err := r.db.Where("status = ? AND show_time_begin <= ? AND show_time_end >= ?", 1, now, now).
		Order("sort DESC").
		Find(&notices).Error

	return notices, err
}

func (r *noticeRepository) GetAllNotices(req *dtos.NoticeListRequest) ([]models.Notice, int64, error) {
	var notices []models.Notice
	var total int64

	query := r.db.Model(&models.Notice{})

	// Apply filters
	if req.Search != "" {
		query = query.Where("title LIKE ?", "%"+req.Search+"%")
	}
	if req.Status != nil {
		query = query.Where("status = ?", *req.Status)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (req.Page - 1) * req.Limit
	err := query.Order("sort DESC").
		Offset(offset).
		Limit(req.Limit).
		Find(&notices).Error

	return notices, total, err
}

func (r *noticeRepository) GetNoticeByID(id uint) (*models.Notice, error) {
	var notice models.Notice
	err := r.db.First(&notice, id).Error
	if err != nil {
		return nil, err
	}
	return &notice, nil
}

func (r *noticeRepository) CreateNotice(notice *models.Notice) error {
	return r.db.Create(notice).Error
}

func (r *noticeRepository) UpdateNotice(id uint, notice *models.Notice) error {
	return r.db.Where("id = ?", id).Updates(notice).Error
}

func (r *noticeRepository) DeleteNotice(id uint) error {
	return r.db.Delete(&models.Notice{}, id).Error
}
