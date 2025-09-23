package handlers

import (
	"gin_me/internal/app/dto"
	"gin_me/internal/app/service"
	utils2 "gin_me/pkg/utils"

	"github.com/gin-gonic/gin"
)

type BackgroundHandler struct {
	backgroundService service.BackgroundService
}

func NewBackgroundHandler(backgroundService service.BackgroundService) *BackgroundHandler {
	return &BackgroundHandler{
		backgroundService: backgroundService,
	}
}

// GetBackground retrieves the background settings (admin only)
func (h *BackgroundHandler) GetBackground(c *gin.Context) {
	background, err := h.backgroundService.GetBackground()
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve background", err.Error())
		return
	}

	utils2.OK(c, "Background retrieved successfully", background)
}

// GetAllBackgrounds retrieves all backgrounds with pagination (admin only)
func (h *BackgroundHandler) GetAllBackgrounds(c *gin.Context) {
	var req dtos.BackgroundListRequest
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

	backgrounds, total, err := h.backgroundService.GetAllBackgrounds(&req)
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve backgrounds", err.Error())
		return
	}

	utils2.OKWithPagination(c, "Backgrounds retrieved successfully", backgrounds, req.Page, req.Limit, total)
}

// UpdateBackground updates the background settings (admin only)
func (h *BackgroundHandler) UpdateBackground(c *gin.Context) {
	var req dtos.UpdateBackgroundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	background, err := h.backgroundService.UpdateBackground(&req)
	if err != nil {
		utils2.BadRequest(c, "Background update failed", err.Error())
		return
	}

	utils2.OK(c, "Background updated successfully", background)
}
