package repositories

// RepositoryFactory provides access to all repositories
type RepositoryFactory struct {
	UserRepository    UserRepository
	AdvertisementRepo AdvertisementRepository
	CategoryRepo      CategoryRepository
	ContactRepo       ContactRepository
	NoticeRepo        NoticeRepository
	BackgroundRepo    BackgroundRepository
}

// NewRepositoryFactory creates and returns a new RepositoryFactory with all repositories initialized
func NewRepositoryFactory() *RepositoryFactory {
	// Create a single DB connection to be shared across all repositories
	baseRepo := NewBaseRepository(nil)

	// Initialize all repositories with the shared base repository
	return &RepositoryFactory{
		UserRepository:    NewUserRepository(nil),
		AdvertisementRepo: &advertisementRepository{baseRepo},
		CategoryRepo:      &categoryRepository{baseRepo},
		ContactRepo:       &contactRepository{baseRepo},
		NoticeRepo:        &noticeRepository{baseRepo},
		BackgroundRepo:    &backgroundRepository{baseRepo},
	}
}

// GetAdvertisementRepository returns the advertisement repository
func (f *RepositoryFactory) GetAdvertisementRepository() AdvertisementRepository {
	return f.AdvertisementRepo
}

// GetCategoryRepository returns the category repository
func (f *RepositoryFactory) GetCategoryRepository() CategoryRepository {
	return f.CategoryRepo
}

// GetContactRepository returns the contact repository
func (f *RepositoryFactory) GetContactRepository() ContactRepository {
	return f.ContactRepo
}

// GetNoticeRepository returns the notice repository
func (f *RepositoryFactory) GetNoticeRepository() NoticeRepository {
	return f.NoticeRepo
}

// GetBackgroundRepository returns the background repository
func (f *RepositoryFactory) GetBackgroundRepository() BackgroundRepository {
	return f.BackgroundRepo
}

// GetUserRepository returns the user repository
func (f *RepositoryFactory) GetUserRepository() UserRepository {
	return f.UserRepository
}
