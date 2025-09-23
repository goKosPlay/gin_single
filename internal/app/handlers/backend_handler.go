package handlers

import (
	"gin_me/internal/app/dto"
	"gin_me/internal/app/service"
	utils2 "gin_me/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BackendHandler struct {
	userService service.UserService
}

// NewBackendHandler creates a new backend handler instance
func NewBackendHandler(userService service.UserService, dataService service.HomeDataService, advertisementService service.AdvertisementService, categoryService service.CategoryService, contactService service.ContactService, noticeService service.NoticeService, backgroundService service.BackgroundService) *BackendHandler {
	return &BackendHandler{
		userService: userService,
	}
}

// GetAllUsers retrieves all users with pagination and filters (admin only)
func (h *BackendHandler) GetAllUsers(c *gin.Context) {
	var req dtos.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils2.BadRequest(c, "Invalid query parameters", err.Error())
		return
	}

	// Apply default values and validation
	if req.Page < 1 {
		req.Page = utils2.DefaultPage
	}
	if req.Limit < 1 || req.Limit > utils2.MaxLimit {
		req.Limit = utils2.DefaultLimit
	}

	users, total, err := h.userService.GetAllUsersWithFilters(&req)
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve users", err.Error())
		return
	}

	utils2.OKWithPagination(c, "Users retrieved successfully", users, req.Page, req.Limit, total)
}

// GetUserByID retrieves a specific user by ID (admin only)
func (h *BackendHandler) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid user ID", "invalid_id")
		return
	}

	user, err := h.userService.GetUserByID(uint(id))
	if err != nil {
		utils2.NotFound(c, "User not found", err.Error())
		return
	}

	utils2.OK(c, "User retrieved successfully", user)
}

// UpdateUser updates a user's information (admin only)
func (h *BackendHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid user ID", "invalid_id")
		return
	}

	var req dtos.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	user, err := h.userService.UpdateUser(uint(id), &req)
	if err != nil {
		utils2.BadRequest(c, "User update failed", err.Error())
		return
	}

	utils2.OK(c, "User updated successfully", user)
}

// DeleteUser soft deletes a user (admin only)
func (h *BackendHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid user ID", "invalid_id")
		return
	}

	err = h.userService.DeleteUser(uint(id))
	if err != nil {
		utils2.BadRequest(c, "User deletion failed", err.Error())
		return
	}

	utils2.OK(c, "User deleted successfully", nil)
}

// CreateUser creates a new user (admin only)
func (h *BackendHandler) CreateUser(c *gin.Context) {
	var req dtos.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	user, err := h.userService.Register(&req)
	if err != nil {
		utils2.BadRequest(c, "User creation failed", err.Error())
		return
	}

	utils2.Created(c, "User created successfully", user)
}

// GetDashboardStats returns dashboard statistics (admin only)
func (h *BackendHandler) GetDashboardStats(c *gin.Context) {
	// Get total users count
	_, total, err := h.userService.GetAllUsers(1, 1)
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve statistics", err.Error())
		return
	}

	stats := map[string]any{
		"total_users": total,
		// Add more statistics as needed
	}

	utils2.OK(c, "Dashboard statistics retrieved successfully", stats)
}
