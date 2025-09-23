package service

import (
	"errors"
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/internal/app/repositories"
	"gin_me/pkg/utils"
)

type CategoryService interface {
	GetAllCategories(req *dtos.CategoryListRequest) ([]models.Category, int64, error)
	GetCategoryByID(id uint) (*models.Category, error)
	CreateCategory(req *dtos.CreateCategoryRequest) (*models.Category, error)
	UpdateCategory(id uint, req *dtos.UpdateCategoryRequest) (*models.Category, error)
	DeleteCategory(id uint) error
}

type categoryService struct {
	categoryRepo repositories.CategoryRepository
}

func NewCategoryService(categoryRepo repositories.CategoryRepository) CategoryService {
	return &categoryService{
		categoryRepo: categoryRepo,
	}
}

func (s *categoryService) GetAllCategories(req *dtos.CategoryListRequest) ([]models.Category, int64, error) {
	// Apply default values and validation
	if req.Page < 1 {
		req.Page = utils.DefaultPage
	}
	if req.Limit < 1 || req.Limit > utils.MaxLimit {
		req.Limit = utils.DefaultLimit
	}

	return s.categoryRepo.GetAllCategories(req)
}

func (s *categoryService) GetCategoryByID(id uint) (*models.Category, error) {
	return s.categoryRepo.GetCategoryByID(id)
}

func (s *categoryService) CreateCategory(req *dtos.CreateCategoryRequest) (*models.Category, error) {
	category := &models.Category{
		Name: req.Name,
		Sort: req.Sort,
	}

	err := s.categoryRepo.CreateCategory(category)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (s *categoryService) UpdateCategory(id uint, req *dtos.UpdateCategoryRequest) (*models.Category, error) {
	_, err := s.categoryRepo.GetCategoryByID(id)
	if err != nil {
		return nil, errors.New("category not found")
	}

	updateData := &models.Category{}
	if req.Name != "" {
		updateData.Name = req.Name
	}
	if req.Sort != nil {
		updateData.Sort = *req.Sort
	}

	err = s.categoryRepo.UpdateCategory(id, updateData)
	if err != nil {
		return nil, err
	}

	return s.categoryRepo.GetCategoryByID(id)
}

func (s *categoryService) DeleteCategory(id uint) error {
	_, err := s.categoryRepo.GetCategoryByID(id)
	if err != nil {
		return errors.New("category not found")
	}

	return s.categoryRepo.DeleteCategory(id)
}
