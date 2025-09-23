package service

import (
	"errors"
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/internal/app/repositories"
	"gin_me/pkg/utils"
)

type NoticeService interface {
	GetAllNotices(req *dtos.NoticeListRequest) ([]models.Notice, int64, error)
	GetNoticeByID(id uint) (*models.Notice, error)
	CreateNotice(req *dtos.CreateNoticeRequest) (*models.Notice, error)
	UpdateNotice(id uint, req *dtos.UpdateNoticeRequest) (*models.Notice, error)
	DeleteNotice(id uint) error
}

type noticeService struct {
	noticeRepo repositories.NoticeRepository
}

func NewNoticeService(noticeRepo repositories.NoticeRepository) NoticeService {
	return &noticeService{
		noticeRepo: noticeRepo,
	}
}

func (s *noticeService) GetAllNotices(req *dtos.NoticeListRequest) ([]models.Notice, int64, error) {
	// Apply default values and validation
	if req.Page < 1 {
		req.Page = utils.DefaultPage
	}
	if req.Limit < 1 || req.Limit > utils.MaxLimit {
		req.Limit = utils.DefaultLimit
	}

	return s.noticeRepo.GetAllNotices(req)
}

func (s *noticeService) GetNoticeByID(id uint) (*models.Notice, error) {
	return s.noticeRepo.GetNoticeByID(id)
}

func (s *noticeService) CreateNotice(req *dtos.CreateNoticeRequest) (*models.Notice, error) {
	notice := &models.Notice{
		Content:       req.Content,
		ShowTimeBegin: req.ShowTimeBegin,
		ShowTimeEnd:   req.ShowTimeEnd,
		Link:          req.Link,
		Creator:       req.Creator,
		Status:        req.Status,
		Sort:          req.Sort,
	}

	if notice.Status == 0 {
		notice.Status = 1 // Default to active
	}

	err := s.noticeRepo.CreateNotice(notice)
	if err != nil {
		return nil, err
	}

	return notice, nil
}

func (s *noticeService) UpdateNotice(id uint, req *dtos.UpdateNoticeRequest) (*models.Notice, error) {
	_, err := s.noticeRepo.GetNoticeByID(id)
	if err != nil {
		return nil, errors.New("notice not found")
	}

	updateData := &models.Notice{}
	if req.Content != "" {
		updateData.Content = req.Content
	}
	if req.ShowTimeBegin != nil {
		updateData.ShowTimeBegin = *req.ShowTimeBegin
	}
	if req.ShowTimeEnd != nil {
		updateData.ShowTimeEnd = *req.ShowTimeEnd
	}
	if req.Link != "" {
		updateData.Link = req.Link
	}
	if req.Creator != "" {
		updateData.Creator = req.Creator
	}
	if req.Status != nil {
		updateData.Status = *req.Status
	}
	if req.Sort != nil {
		updateData.Sort = *req.Sort
	}

	err = s.noticeRepo.UpdateNotice(id, updateData)
	if err != nil {
		return nil, err
	}

	return s.noticeRepo.GetNoticeByID(id)
}

func (s *noticeService) DeleteNotice(id uint) error {
	_, err := s.noticeRepo.GetNoticeByID(id)
	if err != nil {
		return errors.New("notice not found")
	}

	return s.noticeRepo.DeleteNotice(id)
}
