package dtos

// Background DTOs

// BackgroundListRequest represents the request parameters for listing backgrounds with pagination
type BackgroundListRequest struct {
	Page  int `form:"page" json:"page"`
	Limit int `form:"limit" json:"limit"`
}

type UpdateBackgroundRequest struct {
	LeftBackground  *string `json:"leftBackground"`
	RightBackground *string `json:"rightBackground"`
}
