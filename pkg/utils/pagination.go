package utils

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	// Default values for pagination
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

// PaginationRequest represents pagination parameters
type PaginationRequest struct {
	Page  int `json:"page" form:"page" binding:"omitempty,min=1"`
	Limit int `json:"limit" form:"limit" binding:"omitempty,min=1,max=100"`
}

// PaginationResponse represents pagination metadata
type PaginationResponse struct {
	Page         int   `json:"page"`
	Limit        int   `json:"limit"`
	Total        int64 `json:"total"`
	TotalPages   int   `json:"total_pages"`
	HasNext      bool  `json:"has_next"`
	HasPrevious  bool  `json:"has_previous"`
	NextPage     *int  `json:"next_page,omitempty"`
	PreviousPage *int  `json:"previous_page,omitempty"`
}

// PaginatedData represents paginated response data
type PaginatedData struct {
	Data       any                `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

// GetPaginationFromQuery extracts pagination parameters from query string
// and applies default values if not provided
func GetPaginationFromQuery(c *gin.Context) PaginationRequest {
	page, _ := strconv.Atoi(c.DefaultQuery("page", strconv.Itoa(DefaultPage)))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(DefaultLimit)))

	// Apply default values and validate
	if page < 1 {
		page = DefaultPage
	}

	if limit < 1 || limit > MaxLimit {
		limit = DefaultLimit
	}

	return PaginationRequest{
		Page:  page,
		Limit: limit,
	}
}

// WithDefault sets default values for pagination if not set
func (p *PaginationRequest) WithDefault() {
	if p.Page < 1 {
		p.Page = DefaultPage
	}

	if p.Limit < 1 || p.Limit > MaxLimit {
		p.Limit = DefaultLimit
	}
}

// CalculateOffset calculates the database offset from page and limit
func (p *PaginationRequest) CalculateOffset() int {
	return (p.Page - 1) * p.Limit
}

// CreatePaginationResponse creates pagination metadata
func CreatePaginationResponse(page, limit int, total int64) PaginationResponse {
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	var nextPage, prevPage *int

	if page < totalPages {
		next := page + 1
		nextPage = &next
	}

	if page > 1 {
		prev := page - 1
		prevPage = &prev
	}

	return PaginationResponse{
		Page:         page,
		Limit:        limit,
		Total:        total,
		TotalPages:   totalPages,
		HasNext:      nextPage != nil,
		HasPrevious:  prevPage != nil,
		NextPage:     nextPage,
		PreviousPage: prevPage,
	}
}

// CreatePaginatedData creates a complete paginated response
func CreatePaginatedData(data any, page, limit int, total int64) PaginatedData {
	return PaginatedData{
		Data:       data,
		Pagination: CreatePaginationResponse(page, limit, total),
	}
}
