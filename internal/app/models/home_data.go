package models

import "time"

// HomeData represents the aggregated data for the home page
type HomeData struct {
	// Advertisements grouped by type
	AdvertisementGroups []AdvertisementGroup `json:"advertisement_groups"`

	// Categories for navigation
	Categories []Category `json:"categories"`

	// Contact information
	Contacts []Contact `json:"contacts"`

	// Latest notices or announcements
	Notices []Notice `json:"notices"`

	// Background configuration
	Background *Background `json:"background"`

	// Timestamp of when this data was generated
	GeneratedAt time.Time `json:"generated_at"`
}
