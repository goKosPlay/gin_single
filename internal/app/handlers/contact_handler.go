package handlers

import (
	"gin_me/internal/app/dto"
	"gin_me/internal/app/service"
	utils2 "gin_me/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ContactHandler struct {
	contactService service.ContactService
}

// NewContactHandler creates a new ContactHandler with the provided ContactService
func NewContactHandler(contactService service.ContactService) *ContactHandler {
	return &ContactHandler{
		contactService: contactService,
	}
}

// GetAllContacts retrieves all contacts with pagination (admin only)
func (h *ContactHandler) GetAllContacts(c *gin.Context) {
	var req dtos.ContactListRequest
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

	contacts, total, err := h.contactService.GetAllContacts(&req)
	if err != nil {
		utils2.InternalServerError(c, "Failed to retrieve contacts", err.Error())
		return
	}

	utils2.OKWithPagination(c, "Contacts retrieved successfully", contacts, req.Page, req.Limit, total)
}

// GetContactByID retrieves a specific contact by ID (admin only)
func (h *ContactHandler) GetContactByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid contact ID", "invalid_id")
		return
	}

	contact, err := h.contactService.GetContactByID(uint(id))
	if err != nil {
		utils2.NotFound(c, "Contact not found", err.Error())
		return
	}

	utils2.OK(c, "Contact retrieved successfully", contact)
}

// CreateContact creates a new contact (admin only)
func (h *ContactHandler) CreateContact(c *gin.Context) {
	var req dtos.CreateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	contact, err := h.contactService.CreateContact(&req)
	if err != nil {
		utils2.BadRequest(c, "Contact creation failed", err.Error())
		return
	}

	utils2.Created(c, "Contact created successfully", contact)
}

// UpdateContact updates a contact (admin only)
func (h *ContactHandler) UpdateContact(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid contact ID", "invalid_id")
		return
	}

	var req dtos.UpdateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils2.BadRequest(c, "Invalid request data", err.Error())
		return
	}

	contact, err := h.contactService.UpdateContact(uint(id), &req)
	if err != nil {
		utils2.BadRequest(c, "Contact update failed", err.Error())
		return
	}

	utils2.OK(c, "Contact updated successfully", contact)
}

// DeleteContact deletes a contact (admin only)
func (h *ContactHandler) DeleteContact(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		utils2.BadRequest(c, "Invalid contact ID", "invalid_id")
		return
	}

	err = h.contactService.DeleteContact(uint(id))
	if err != nil {
		utils2.BadRequest(c, "Contact deletion failed", err.Error())
		return
	}

	utils2.OK(c, "Contact deleted successfully", nil)
}
