package handlers

import (
	"gin_me/internal/app/middleware"
	service2 "gin_me/internal/app/service"
	"gin_me/pkg/utils"

	"github.com/gin-gonic/gin"
)

type FrontendHandler struct {
	userService     service2.UserService
	homeDataService service2.HomeDataService
}

// NewFrontendHandler creates a new frontend handler instance
func NewFrontendHandler(userService service2.UserService, homeDataService service2.HomeDataService, service service2.AdvertisementService, categoryService service2.CategoryService, contactService service2.ContactService, noticeService service2.NoticeService, backgroundService service2.BackgroundService) *FrontendHandler {
	return &FrontendHandler{
		userService:     userService,
		homeDataService: homeDataService,
	}
}

// GetProfile gets the current user's profile (requires authentication)
func (h *FrontendHandler) GetProfile(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		utils.Unauthorized(c, "User ID not found in token", "invalid_token")
		return
	}

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		utils.NotFound(c, "User not found", err.Error())
		return
	}

	utils.OK(c, "Profile retrieved successfully", user)
}

// GetHomeData handles the frontend home page data request
func (h *FrontendHandler) GetHomeData(c *gin.Context) {
	data, err := h.homeDataService.GetHomeData()
	if err != nil {
		utils.InternalServerError(c, "Failed to retrieve home data", err.Error())
		return
	}

	utils.OK(c, "Successful operation", data)
}
