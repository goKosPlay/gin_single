package handlers

import (
	"gin_me/internal/app/dto"
	"gin_me/internal/app/service"
	utils2 "gin_me/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdvertisementHandler struct {
	advertisementService service.AdvertisementService
}

func NewAdvertisementHandler(advertisementService service.AdvertisementService) *AdvertisementHandler {
	return &AdvertisementHandler{
		advertisementService: advertisementService,
	}
}

// GetAllAdvertisements retrieves all advertisements with pagination (admin only)
func (h *AdvertisementHandler) GetAllAdvertisements(c *gin.Context) {
	var req dtos.AdvertisementListRequest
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

	advertisements, total, err := h.advertisementService.GetAllAdvertisements(&req)
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve advertisements", err.Error())
		return
	}

	utils2.OKWithPagination(c, "Advertisements retrieved successfully", advertisements, req.Page, req.Limit, total)
}

// GetAdvertisementByID retrieves a specific advertisement by ID (admin only)
func (h *AdvertisementHandler) GetAdvertisementByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid advertisement ID", "invalid_id")
		return
	}

	advertisement, err := h.advertisementService.GetAdvertisementByID(uint(id))
	if err != nil {
		utils2.NotFound(c, "Advertisement not found", err.Error())
		return
	}

	utils2.OK(c, "Advertisement retrieved successfully", advertisement)
}

// CreateAdvertisement creates a new advertisement (admin only)
func (h *AdvertisementHandler) CreateAdvertisement(c *gin.Context) {
	var req dtos.CreateAdvertisementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	advertisement, err := h.advertisementService.CreateAdvertisement(&req)
	if err != nil {
		utils2.BadRequest(c, "Advertisement creation failed", err.Error())
		return
	}

	utils2.Created(c, "Advertisement created successfully", advertisement)
}

// UpdateAdvertisement updates an advertisement (admin only)
func (h *AdvertisementHandler) UpdateAdvertisement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid advertisement ID", "invalid_id")
		return
	}

	var req dtos.UpdateAdvertisementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	advertisement, err := h.advertisementService.UpdateAdvertisement(uint(id), &req)
	if err != nil {
		utils2.BadRequest(c, "Advertisement update failed", err.Error())
		return
	}

	utils2.OK(c, "Advertisement updated successfully", advertisement)
}

// DeleteAdvertisement deletes an advertisement (admin only)
func (h *AdvertisementHandler) DeleteAdvertisement(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid advertisement ID", "invalid_id")
		return
	}

	err = h.advertisementService.DeleteAdvertisement(uint(id))
	if err != nil {
		utils2.BadRequest(c, "Advertisement deletion failed", err.Error())
		return
	}

	utils2.OK(c, "Advertisement deleted successfully", nil)
}
