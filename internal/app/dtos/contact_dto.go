package dtos

// Contact DTOs
type CreateContactRequest struct {
	Name   string `json:"name" binding:"required"`
	Link   string `json:"link" binding:"required"`
	PicURL string `json:"picUrl"`
}

type UpdateContactRequest struct {
	Name   string `json:"name"`
	Link   string `json:"link"`
	PicURL string `json:"picUrl"`
}

type ContactListRequest struct {
	Page   int    `json:"page" form:"page" binding:"omitempty,min=1"`
	Limit  int    `json:"limit" form:"limit" binding:"omitempty,min=1,max=100"`
	Search string `json:"search" form:"search"`
}
