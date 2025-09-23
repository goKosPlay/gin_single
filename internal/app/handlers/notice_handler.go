package handlers

import (
	"gin_me/internal/app/dto"
	"gin_me/internal/app/service"
	utils2 "gin_me/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NoticeHandler struct {
	noticeService service.NoticeService
}

func NewNoticeHandler(noticeService service.NoticeService) *NoticeHandler {
	return &NoticeHandler{
		noticeService: noticeService,
	}
}

// GetAllNotices retrieves all notices with pagination (admin only)
func (h *NoticeHandler) GetAllNotices(c *gin.Context) {
	var req dtos.NoticeListRequest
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

	notices, total, err := h.noticeService.GetAllNotices(&req)
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve notices", err.Error())
		return
	}

	utils2.OKWithPagination(c, "Notices retrieved successfully", notices, req.Page, req.Limit, total)
}

// GetNoticeByID retrieves a specific notice by ID (admin only)
func (h *NoticeHandler) GetNoticeByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid notice ID", "invalid_id")
		return
	}

	notice, err := h.noticeService.GetNoticeByID(uint(id))
	if err != nil {
		utils2.NotFound(c, "Notice not found", err.Error())
		return
	}

	utils2.OK(c, "Notice retrieved successfully", notice)
}

// CreateNotice creates a new notice (admin only)
func (h *NoticeHandler) CreateNotice(c *gin.Context) {
	var req dtos.CreateNoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	notice, err := h.noticeService.CreateNotice(&req)
	if err != nil {
		utils2.BadRequest(c, "Notice creation failed", err.Error())
		return
	}

	utils2.Created(c, "Notice created successfully", notice)
}

// UpdateNotice updates a notice (admin only)
func (h *NoticeHandler) UpdateNotice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid notice ID", "invalid_id")
		return
	}

	var req dtos.UpdateNoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	notice, err := h.noticeService.UpdateNotice(uint(id), &req)
	if err != nil {
		utils2.BadRequest(c, "Notice update failed", err.Error())
		return
	}

	utils2.OK(c, "Notice updated successfully", notice)
}

// DeleteNotice deletes a notice (admin only)
func (h *NoticeHandler) DeleteNotice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid notice ID", "invalid_id")
		return
	}

	err = h.noticeService.DeleteNotice(uint(id))
	if err != nil {
		utils2.BadRequest(c, "Notice deletion failed", err.Error())
		return
	}

	utils2.OK(c, "Notice deleted successfully", nil)
}
