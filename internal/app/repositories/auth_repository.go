package repositories

import (
	"gin_me/internal/app/models"

	"gorm.io/gorm"
)

type AuthRepository interface {
	// CreateUser creates a new user in the database
	CreateUser(user *models.User) error
	// GetUserByEmail retrieves a user by email
	GetUserByEmail(email string) (*models.User, error)
	// UpdateUser updates a user in the database
	UpdateUser(user *models.User) error
	// GetUserByID retrieves a user by ID
	GetUserByID(id uint) (*models.User, error)
	// UpdateUserPassword updates a user's password
	UpdateUserPassword(userID uint, hashedPassword string) error
}

type authRepository struct {
	*BaseRepository
}

// NewAuthRepository creates a new auth repository instance
func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// CreateUser creates a new user in the database
func (r *authRepository) CreateUser(user *models.User) error {
	return r.DB().Create(user).Error
}

// GetUserByEmail retrieves a user by email
func (r *authRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.DB().Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates a user in the database
func (r *authRepository) UpdateUser(user *models.User) error {
	return r.DB().Save(user).Error
}

// GetUserByID retrieves a user by ID
func (r *authRepository) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := r.DB().First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUserPassword updates a user's password
func (r *authRepository) UpdateUserPassword(userID uint, hashedPassword string) error {
	return r.DB().Model(&models.User{}).Where("id = ?", userID).
		Update("password", hashedPassword).Error
}
