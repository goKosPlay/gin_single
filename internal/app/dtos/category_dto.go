package dtos

// Category DTOs
type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required"`
	Sort int    `json:"sort"`
}

type UpdateCategoryRequest struct {
	Name string `json:"name"`
	Sort *int   `json:"sort"`
}

type CategoryListRequest struct {
	Page   int    `json:"page" form:"page" binding:"omitempty,min=1"`
	Limit  int    `json:"limit" form:"limit" binding:"omitempty,min=1,max=100"`
	Search string `json:"search" form:"search"`
}
