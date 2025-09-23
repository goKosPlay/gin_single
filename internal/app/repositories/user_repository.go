package repositories

import (
	"gin_me/internal/app/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *models.User) error
	GetByID(id uint) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetByUsername(username string) (*models.User, error)
	Update(user *models.User) error
	Delete(id uint) error
	GetAll(limit, offset int) ([]models.User, error)
	GetAllWithFilters(limit, offset int, search, role string, active *bool) ([]models.User, error)
	Count() (int64, error)
	CountWithFilters(search, role string, active *bool) (int64, error)
}

type userRepository struct {
	*BaseRepository
}

// NewUserRepository creates a new user repository instance
func NewUserRepository(*gorm.DB) UserRepository {
	return &userRepository{
		BaseRepository: NewBaseRepository(nil),
	}
}

// Create creates a new user in the database
func (r *userRepository) Create(user *models.User) error {
	return r.DB().Create(user).Error
}

// GetByID retrieves a user by ID
func (r *userRepository) GetByID(id uint) (*models.User, error) {
	var user models.User
	err := r.DB().First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByEmail retrieves a user by email
func (r *userRepository) GetByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.DB().Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByUsername retrieves a user by username
func (r *userRepository) GetByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.DB().Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update updates a user in the database
func (r *userRepository) Update(user *models.User) error {
	return r.DB().Save(user).Error
}

// Delete soft deletes a user by ID
func (r *userRepository) Delete(id uint) error {
	return r.DB().Delete(&models.User{}, id).Error
}

// GetAll retrieves all users with pagination
func (r *userRepository) GetAll(limit, offset int) ([]models.User, error) {
	var users []models.User
	err := r.DB().Limit(limit).Offset(offset).Find(&users).Error
	return users, err
}

// Count returns the total number of users
func (r *userRepository) Count() (int64, error) {
	var count int64
	err := r.DB().Model(&models.User{}).Count(&count).Error
	return count, err
}

// GetAllWithFilters retrieves users with filters and pagination
func (r *userRepository) GetAllWithFilters(limit, offset int, search, role string, active *bool) ([]models.User, error) {
	var users []models.User
	query := r.db.Model(&models.User{})

	// Apply search filter
	if search != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Apply role filter
	if role != "" {
		query = query.Where("role = ?", role)
	}

	// Apply active filter
	if active != nil {
		query = query.Where("is_active = ?", *active)
	}

	err := query.Limit(limit).Offset(offset).Find(&users).Error
	return users, err
}

// CountWithFilters returns the total number of users with filters
func (r *userRepository) CountWithFilters(search, role string, active *bool) (int64, error) {
	var count int64
	query := r.db.Model(&models.User{})

	// Apply search filter
	if search != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Apply role filter
	if role != "" {
		query = query.Where("role = ?", role)
	}

	// Apply active filter
	if active != nil {
		query = query.Where("is_active = ?", *active)
	}

	err := query.Count(&count).Error
	return count, err
}
