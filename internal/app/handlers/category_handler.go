package handlers

import (
	"gin_me/internal/app/dto"
	"gin_me/internal/app/service"
	utils2 "gin_me/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	categoryService service.CategoryService
}

// NewCategoryHandler creates a new CategoryHandler with the provided CategoryService
func NewCategoryHandler(categoryService service.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		categoryService: categoryService,
	}
}

// GetAllCategories retrieves all categories with pagination (admin only)
func (h *CategoryHandler) GetAllCategories(c *gin.Context) {
	var req dtos.CategoryListRequest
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

	categories, total, err := h.categoryService.GetAllCategories(&req)
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve categories", err.Error())
		return
	}

	utils2.OKWithPagination(c, "Categories retrieved successfully", categories, req.Page, req.Limit, total)
}

// GetCategoryByID retrieves a specific category by ID (admin only)
func (h *CategoryHandler) GetCategoryByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid category ID", "invalid_id")
		return
	}

	category, err := h.categoryService.GetCategoryByID(uint(id))
	if err != nil {
		utils2.NotFound(c, "Category not found", err.Error())
		return
	}

	utils2.OK(c, "Category retrieved successfully", category)
}

// CreateCategory creates a new category (admin only)
func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req dtos.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	category, err := h.categoryService.CreateCategory(&req)
	if err != nil {
		utils2.BadRequest(c, "Category creation failed", err.Error())
		return
	}

	utils2.Created(c, "Category created successfully", category)
}

// UpdateCategory updates a category (admin only)
func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid category ID", "invalid_id")
		return
	}

	var req dtos.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	category, err := h.categoryService.UpdateCategory(uint(id), &req)
	if err != nil {
		utils2.BadRequest(c, "Category update failed", err.Error())
		return
	}

	utils2.OK(c, "Category updated successfully", category)
}

// DeleteCategory deletes a category (admin only)
func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid category ID", "invalid_id")
		return
	}

	err = h.categoryService.DeleteCategory(uint(id))
	if err != nil {
		utils2.BadRequest(c, "Category deletion failed", err.Error())
		return
	}

	utils2.OK(c, "Category deleted successfully", nil)
}
