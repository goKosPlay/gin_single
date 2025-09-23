package repositories

import (
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/models"
	"gin_me/pkg/utils"

	"gorm.io/gorm"
)

type ContactRepository interface {
	GetActiveContacts() ([]models.Contact, error)
	GetAllContacts(req *dtos.ContactListRequest) ([]models.Contact, int64, error)
	GetContactByID(id uint) (*models.Contact, error)
	CreateContact(contact *models.Contact) error
	UpdateContact(id uint, contact *models.Contact) error
	DeleteContact(id uint) error
}

type contactRepository struct {
	*BaseRepository
}

func NewContactRepository(*gorm.DB) ContactRepository {
	return &contactRepository{
		BaseRepository: NewBaseRepository(utils.GetDB()),
	}
}

func (r *contactRepository) GetActiveContacts() ([]models.Contact, error) {
	var contacts []models.Contact
	err := r.db.Find(&contacts).Error
	return contacts, err
}

func (r *contactRepository) GetAllContacts(req *dtos.ContactListRequest) ([]models.Contact, int64, error) {
	var contacts []models.Contact
	var total int64

	query := r.db.Model(&models.Contact{})

	if req.Search != "" {
		query = query.Where("name LIKE ?", "%"+req.Search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.Limit
	err := query.Order("created_at DESC").
		Offset(offset).
		Limit(req.Limit).
		Find(&contacts).Error

	return contacts, total, err
}

func (r *contactRepository) GetContactByID(id uint) (*models.Contact, error) {
	var contact models.Contact
	err := r.db.First(&contact, id).Error
	if err != nil {
		return nil, err
	}
	return &contact, nil
}

func (r *contactRepository) CreateContact(contact *models.Contact) error {
	return r.db.Create(contact).Error
}

func (r *contactRepository) UpdateContact(id uint, contact *models.Contact) error {
	return r.db.Where("id = ?", id).Updates(contact).Error
}

func (r *contactRepository) DeleteContact(id uint) error {
	return r.db.Delete(&models.Contact{}, id).Error
}
