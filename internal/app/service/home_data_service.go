package service

import (
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/internal/app/repositories"
)

type HomeDataService interface {
	GetHomeData() (*dtos.HomeResponse, error)
}

type homeDataService struct {
	repoFactory *repositories.RepositoryFactory
}

// NewHomeDataService creates a new instance of HomeDataService with the provided repository factory
func NewHomeDataService(repoFactory *repositories.RepositoryFactory) HomeDataService {
	return &homeDataService{
		repoFactory: repoFactory,
	}
}

// GetHomeData aggregates all home page data
func (s *homeDataService) GetHomeData() (*dtos.HomeResponse, error) {
	// Get all active advertisements and group by type
	advertisements, err := s.repoFactory.GetAdvertisementRepository().GetActiveAdvertisements()
	if err != nil {
		return nil, err
	}

	// Group advertisements by type
	advGroups := s.groupAdvertisementsByType(advertisements)

	// Get categories
	categories, err := s.repoFactory.GetCategoryRepository().GetActiveCategories()
	if err != nil {
		return nil, err
	}

	// Get contacts
	contacts, err := s.repoFactory.GetContactRepository().GetActiveContacts()
	if err != nil {
		return nil, err
	}

	// Get notices
	notices, err := s.repoFactory.GetNoticeRepository().GetActiveNotices()
	if err != nil {
		return nil, err
	}

	// Get background
	background, err := s.repoFactory.GetBackgroundRepository().GetBackground()
	if err != nil {
		return nil, err
	}

	response := &dtos.HomeResponse{
		Advs:       advGroups,
		Categories: categories,
		Contacts:   contacts,
		Notices:    notices,
		Background: *background,
	}

	return response, nil
}

func (s *homeDataService) groupAdvertisementsByType(advertisements []models.Advertisement) []models.AdvertisementGroup {
	// Define advertisement types in order
	advTypes := []string{
		"首页",
		"顶飘广告",
		"banner位",
		"横幅广告",
		"图标广告",
		"炮台广告",
		"底飘广告",
		"弹窗广告",
	}

	var groups []models.AdvertisementGroup

	for _, advType := range advTypes {
		var advList []models.Advertisement

		// Filter advertisements by type
		for _, ad := range advertisements {
			if ad.Type == advType {
				advList = append(advList, ad)
			}
		}

		// Create group (even if empty)
		group := models.AdvertisementGroup{
			AdvType: advType,
			AdvList: advList,
		}
		groups = append(groups, group)
	}

	return groups
}
