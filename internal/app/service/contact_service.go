package service

import (
	"errors"
	"gin_me/internal/app/dtos"
	"gin_me/internal/app/repositories"

	"gin_me/internal/app/models"

	"gin_me/pkg/utils"
)

type ContactService interface {
	GetAllContacts(req *dtos.ContactListRequest) ([]models.Contact, int64, error)
	GetContactByID(id uint) (*models.Contact, error)
	CreateContact(req *dtos.CreateContactRequest) (*models.Contact, error)
	UpdateContact(id uint, req *dtos.UpdateContactRequest) (*models.Contact, error)
	DeleteContact(id uint) error
}

type contactService struct {
	contactRepo repositories.ContactRepository
}

func NewContactService(contactRepo repositories.ContactRepository) ContactService {
	return &contactService{
		contactRepo: contactRepo,
	}
}

func (s *contactService) GetAllContacts(req *dtos.ContactListRequest) ([]models.Contact, int64, error) {
	// Apply default values and validation
	if req.Page < 1 {
		req.Page = utils.DefaultPage
	}
	if req.Limit < 1 || req.Limit > utils.MaxLimit {
		req.Limit = utils.DefaultLimit
	}

	return s.contactRepo.GetAllContacts(req)
}

func (s *contactService) GetContactByID(id uint) (*models.Contact, error) {
	return s.contactRepo.GetContactByID(id)
}

func (s *contactService) CreateContact(req *dtos.CreateContactRequest) (*models.Contact, error) {
	contact := &models.Contact{
		Name:   req.Name,
		Link:   req.Link,
		PicURL: req.PicURL,
	}

	err := s.contactRepo.CreateContact(contact)
	if err != nil {
		return nil, err
	}

	return contact, nil
}

func (s *contactService) UpdateContact(id uint, req *dtos.UpdateContactRequest) (*models.Contact, error) {
	_, err := s.contactRepo.GetContactByID(id)
	if err != nil {
		return nil, errors.New("contact not found")
	}

	updateData := &models.Contact{}
	if req.Name != "" {
		updateData.Name = req.Name
	}
	if req.Link != "" {
		updateData.Link = req.Link
	}
	if req.PicURL != "" {
		updateData.PicURL = req.PicURL
	}

	err = s.contactRepo.UpdateContact(id, updateData)
	if err != nil {
		return nil, err
	}

	return s.contactRepo.GetContactByID(id)
}

func (s *contactService) DeleteContact(id uint) error {
	_, err := s.contactRepo.GetContactByID(id)
	if err != nil {
		return errors.New("contact not found")
	}

	return s.contactRepo.DeleteContact(id)
}
