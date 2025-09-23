package repositories

import (
	"gin_me/internal/app/dtos"
	models2 "gin_me/internal/app/models"
	"gin_me/pkg/utils"

	"gorm.io/gorm"
)

type Repository interface {
	// Advertisement methods
	GetActiveAdvertisements() ([]models2.Advertisement, error)
	GetAdvertisementsByType(advType string) ([]models2.Advertisement, error)
	GetAllAdvertisements(req *dtos.AdvertisementListRequest) ([]models2.Advertisement, int64, error)
	GetAdvertisementByID(id uint) (*models2.Advertisement, error)
	CreateAdvertisement(advertisement *models2.Advertisement) error
	UpdateAdvertisement(id uint, advertisement *models2.Advertisement) error
	DeleteAdvertisement(id uint) error

	// Category methods
	GetActiveCategories() ([]models2.Category, error)
	GetAllCategories(req *dtos.CategoryListRequest) ([]models2.Category, int64, error)
	GetCategoryByID(id uint) (*models2.Category, error)
	CreateCategory(category *models2.Category) error
	UpdateCategory(id uint, category *models2.Category) error
	/* <<<<<<<<<<<<<<  ✨ Windsurf Command ⭐ >>>>>>>>>>>>>>>> */
	// DeleteCategory deletes a category (admin only)
	// @param id the ID of the category to delete
	// @return error if deleting the category fails
	/* <<<<<<<<<<  0e633311-ddb8-4d39-9e6b-03a1f95d026e  >>>>>>>>>>> */
	DeleteCategory(id uint) error

	// Contact methods
	GetActiveContacts() ([]models2.Contact, error)
	GetAllContacts(req *dtos.ContactListRequest) ([]models2.Contact, int64, error)
	GetContactByID(id uint) (*models2.Contact, error)
	CreateContact(contact *models2.Contact) error
	UpdateContact(id uint, contact *models2.Contact) error
	DeleteContact(id uint) error

	// Notice methods
	GetActiveNotices() ([]models2.Notice, error)
	GetAllNotices(req *dtos.NoticeListRequest) ([]models2.Notice, int64, error)
	GetNoticeByID(id uint) (*models2.Notice, error)
	CreateNotice(notice *models2.Notice) error
	UpdateNotice(id uint, notice *models2.Notice) error
	DeleteNotice(id uint) error

	// Background methods
	GetBackground() (*models2.Background, error)
	UpdateBackground(background *models2.Background) error
}

// BaseRepository provides common database operations
// that can be embedded in other repository implementations
type BaseRepository struct {
	db *gorm.DB
}

// NewBaseRepository creates a new BaseRepository instance
func NewBaseRepository(db *gorm.DB) *BaseRepository {
	if db == nil {
		db = utils.GetDB()
	}
	return &BaseRepository{db: db}
}

// DB returns the underlying database connection
func (r *BaseRepository) DB() *gorm.DB {
	return r.db
}

// Begin starts a new transaction
func (r *BaseRepository) Begin() *gorm.DB {
	return r.db.Begin()
}

// Commit commits a transaction
func (r *BaseRepository) Commit(tx *gorm.DB) error {
	return tx.Commit().Error
}

// Rollback rolls back a transaction
func (r *BaseRepository) Rollback(tx *gorm.DB) error {
	return tx.Rollback().Error
}
