package utils

import (
	"gin_me/internal/app/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ResponseUtil provides utility methods for API responses
type ResponseUtil struct{}

// NewResponseUtil creates a new response utility instance
func NewResponseUtil() *ResponseUtil {
	return &ResponseUtil{}
}

// Success sends a successful response
func (r *ResponseUtil) Success(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, dtos.APIResponse{
		Code:    201, // Default success code
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SuccessWithCode sends a successful response with custom code
func (r *ResponseUtil) SuccessWithCode(c *gin.Context, statusCode int, code int, message string, data any) {
	c.JSON(statusCode, dtos.APIResponse{
		Code:    code,
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Failed sends a failed response
func (r *ResponseUtil) Failed(c *gin.Context, statusCode int, message string, error string) {
	c.JSON(statusCode, dtos.APIResponse{
		Code:    statusCode, // Use HTTP status code as default error code
		Success: false,
		Message: message,
		Error:   error,
	})
}

// FailedWithCode sends a failed response with custom code
func (r *ResponseUtil) FailedWithCode(c *gin.Context, statusCode int, code int, message string, error string) {
	c.JSON(statusCode, dtos.APIResponse{
		Code:    code,
		Success: false,
		Message: message,
		Error:   error,
	})
}

// SuccessWithPagination sends a successful response with pagination
func (r *ResponseUtil) SuccessWithPagination(c *gin.Context, statusCode int, message string, data any, page, limit int, total int64) {
	paginatedData := CreatePaginatedData(data, page, limit, total)

	c.JSON(statusCode, dtos.APIResponse{
		Code:    201, // Default success code
		Success: true,
		Message: message,
		Data:    paginatedData,
	})
}

// SuccessWithPaginationAndCode sends a successful response with pagination and custom code
func (r *ResponseUtil) SuccessWithPaginationAndCode(c *gin.Context, statusCode int, code int, message string, data any, page, limit int, total int64) {
	paginatedData := CreatePaginatedData(data, page, limit, total)

	c.JSON(statusCode, dtos.APIResponse{
		Code:    code,
		Success: true,
		Message: message,
		Data:    paginatedData,
	})
}

// Common custom response codes
const (
	// Success codes
	CodeSuccess = 201 // General success
	CodeCreated = 201 // Resource created successfully
	CodeUpdated = 201 // Resource updated successfully
	CodeDeleted = 201 // Resource deleted successfully

	// Error codes
	CodeValidationError     = 1001 // Input validation failed
	CodeAuthenticationError = 1002 // Authentication failed
	CodeAuthorizationError  = 1003 // Authorization failed
	CodeResourceNotFound    = 1004 // Resource not found
	CodeDuplicateResource   = 1005 // Resource already exists
	CodeInternalError       = 1006 // Internal server error
	CodeDatabaseError       = 1007 // Database operation failed
)

// Global response utility instance
var Response = NewResponseUtil()

// Convenience functions for common response patterns

// OK sends a 200 OK response
func OK(c *gin.Context, message string, data any) {
	Response.Success(c, http.StatusOK, message, data)
}

// OKWithCode sends a 200 OK response with custom code
func OKWithCode(c *gin.Context, code int, message string, data any) {
	Response.SuccessWithCode(c, http.StatusOK, code, message, data)
}

// Created sends a 201 Created response
func Created(c *gin.Context, message string, data any) {
	Response.SuccessWithCode(c, http.StatusCreated, CodeCreated, message, data)
}

// BadRequest sends a 400 Bad Request response
func BadRequest(c *gin.Context, message string, error string) {
	Response.FailedWithCode(c, http.StatusBadRequest, CodeValidationError, message, error)
}

// BadRequestWithCode sends a 400 Bad Request response with custom code
func BadRequestWithCode(c *gin.Context, code int, message string, error string) {
	Response.FailedWithCode(c, http.StatusBadRequest, code, message, error)
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *gin.Context, message string, error string) {
	Response.FailedWithCode(c, http.StatusUnauthorized, CodeAuthenticationError, message, error)
}

// Forbidden sends a 403 Forbidden response
func Forbidden(c *gin.Context, message string, error string) {
	Response.FailedWithCode(c, http.StatusForbidden, CodeAuthorizationError, message, error)
}

// NotFound sends a 404 Not Found response
func NotFound(c *gin.Context, message string, error string) {
	Response.FailedWithCode(c, http.StatusNotFound, CodeResourceNotFound, message, error)
}

// InternalServerError sends a 500 Internal Server Error response
func InternalServerError(c *gin.Context, message string, error string) {
	Response.FailedWithCode(c, http.StatusInternalServerError, CodeInternalError, message, error)
}

// OKWithPagination sends a 200 OK response with pagination
func OKWithPagination(c *gin.Context, message string, data any, page, limit int, total int64) {
	Response.SuccessWithPagination(c, http.StatusOK, message, data, page, limit, total)
}

// OKWithPaginationAndCode sends a 200 OK response with pagination and custom code
func OKWithPaginationAndCode(c *gin.Context, code int, message string, data any, page, limit int, total int64) {
	Response.SuccessWithPaginationAndCode(c, http.StatusOK, code, message, data, page, limit, total)
}
