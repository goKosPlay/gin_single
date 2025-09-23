package service

import (
	"errors"
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/internal/app/repositories"
	utils2 "gin_me/pkg/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService interface {
	Register(req *dtos.RegisterRequest) (*dtos.UserResponse, error)
	Login(req *dtos.LoginRequest) (*dtos.LoginResponse, error)
	GetUserByID(id uint) (*dtos.UserResponse, error)
	UpdateUser(id uint, req *dtos.UpdateUserRequest) (*dtos.UserResponse, error)
	ChangePassword(id uint, req *dtos.ChangePasswordRequest) error
	DeleteUser(id uint) error
	GetAllUsers(page, limit int) ([]dtos.UserResponse, int64, error)
	GetAllUsersWithFilters(req *dtos.UserListRequest) ([]dtos.UserResponse, int64, error)
}

type userService struct {
	userRepo repositories.UserRepository
}

// NewUserService creates a new user my-service instance
func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// Register creates a new user account
func (s *userService) Register(req *dtos.RegisterRequest) (*dtos.UserResponse, error) {
	// Check if user already exists by email
	if _, err := s.userRepo.GetByEmail(req.Email); err == nil {
		return nil, errors.New("user with this email already exists")
	}

	// Check if user already exists by username
	if _, err := s.userRepo.GetByUsername(req.Username); err == nil {
		return nil, errors.New("user with this username already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     "user",
		IsActive: true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return s.modelToResponse(user), nil
}

// Login authenticates a user and returns a JWT token
func (s *userService) Login(req *dtos.LoginRequest) (*dtos.LoginResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("failed to get user")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("user account is deactivated")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := utils2.GenerateToken(user.ID, user.Username, user.Email, user.Role)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &dtos.LoginResponse{
		Token: token,
		User:  *s.modelToResponse(user),
	}, nil
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(id uint) (*dtos.UserResponse, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to get user")
	}

	return s.modelToResponse(user), nil
}

// UpdateUser updates user information
func (s *userService) UpdateUser(id uint, req *dtos.UpdateUserRequest) (*dtos.UserResponse, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to get user")
	}

	// Update fields if provided
	if req.Username != "" {
		// Check if username is already taken by another user
		if existingUser, err := s.userRepo.GetByUsername(req.Username); err == nil && existingUser.ID != id {
			return nil, errors.New("username already taken")
		}
		user.Username = req.Username
	}

	if req.Email != "" {
		// Check if email is already taken by another user
		if existingUser, err := s.userRepo.GetByEmail(req.Email); err == nil && existingUser.ID != id {
			return nil, errors.New("email already taken")
		}
		user.Email = req.Email
	}

	if req.Role != "" {
		user.Role = req.Role
	}

	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, errors.New("failed to update user")
	}

	return s.modelToResponse(user), nil
}

// ChangePassword changes user password
func (s *userService) ChangePassword(id uint, req *dtos.ChangePasswordRequest) error {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return errors.New("failed to get user")
	}

	// Verify old password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.New("invalid old password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash new password")
	}

	user.Password = string(hashedPassword)

	if err := s.userRepo.Update(user); err != nil {
		return errors.New("failed to update password")
	}

	return nil
}

// DeleteUser soft deletes a user
func (s *userService) DeleteUser(id uint) error {
	if _, err := s.userRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return errors.New("failed to get user")
	}

	if err := s.userRepo.Delete(id); err != nil {
		return errors.New("failed to delete user")
	}
	return nil
}

// GetAllUsers retrieves all users with pagination
// Deprecated: Use GetAllUsersWithFilters instead for better pagination support
func (s *userService) GetAllUsers(page, limit int) ([]dtos.UserResponse, int64, error) {
	// Apply default values and validation
	if page < 1 {
		page = utils2.DefaultPage
	}
	if limit < 1 || limit > utils2.MaxLimit {
		limit = utils2.DefaultLimit
	}

	// First get the paginated users
	users, err := s.userRepo.GetAll(limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}

	// Then get the total count
	total, err := s.userRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	// Convert models to response DTOs
	var response []dtos.UserResponse
	for _, user := range users {
		response = append(response, *s.modelToResponse(&user))
	}

	return response, total, nil
}

// GetAllUsersWithFilters retrieves users with filters and pagination
func (s *userService) GetAllUsersWithFilters(req *dtos.UserListRequest) ([]dtos.UserResponse, int64, error) {
	// Apply default values and validation
	if req.Page < 1 {
		req.Page = utils2.DefaultPage
	}
	if req.Limit < 1 || req.Limit > utils2.MaxLimit {
		req.Limit = utils2.DefaultLimit
	}

	offset := (req.Page - 1) * req.Limit

	users, err := s.userRepo.GetAllWithFilters(req.Limit, offset, req.Search, req.Role, req.Active)
	if err != nil {
		return nil, 0, errors.New("failed to get users")
	}

	total, err := s.userRepo.CountWithFilters(req.Search, req.Role, req.Active)
	if err != nil {
		return nil, 0, errors.New("failed to count users")
	}

	var responses []dtos.UserResponse
	for _, user := range users {
		responses = append(responses, *s.modelToResponse(&user))
	}

	return responses, total, nil
}

// modelToResponse converts a user model to response DTO
func (s *userService) modelToResponse(user *models.User) *dtos.UserResponse {
	return &dtos.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Role:      user.Role,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
