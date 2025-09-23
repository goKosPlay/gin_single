package repositories

import (
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/pkg/utils"

	"gorm.io/gorm"
)

type CategoryRepository interface {
	GetActiveCategories() ([]models.Category, error)
	GetAllCategories(req *dtos.CategoryListRequest) ([]models.Category, int64, error)
	GetCategoryByID(id uint) (*models.Category, error)
	CreateCategory(category *models.Category) error
	UpdateCategory(id uint, category *models.Category) error
	DeleteCategory(id uint) error
}

type categoryRepository struct {
	*BaseRepository
}

func NewCategoryRepository(*gorm.DB) CategoryRepository {
	return &categoryRepository{
		BaseRepository: NewBaseRepository(utils.GetDB()),
	}
}

func (r *categoryRepository) GetActiveCategories() ([]models.Category, error) {
	var categories []models.Category
	err := r.db.Order("sort ASC").Find(&categories).Error
	return categories, err
}

func (r *categoryRepository) GetAllCategories(req *dtos.CategoryListRequest) ([]models.Category, int64, error) {
	var categories []models.Category
	var total int64

	query := r.db.Model(&models.Category{})

	if req.Search != "" {
		query = query.Where("name LIKE ?", "%"+req.Search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.Limit
	err := query.Order("sort ASC").
		Offset(offset).
		Limit(req.Limit).
		Find(&categories).Error

	return categories, total, err
}

func (r *categoryRepository) GetCategoryByID(id uint) (*models.Category, error) {
	var category models.Category
	err := r.db.First(&category, id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) CreateCategory(category *models.Category) error {
	return r.db.Create(category).Error
}

func (r *categoryRepository) UpdateCategory(id uint, category *models.Category) error {
	return r.db.Where("id = ?", id).Updates(category).Error
}

func (r *categoryRepository) DeleteCategory(id uint) error {
	return r.db.Delete(&models.Category{}, id).Error
}
