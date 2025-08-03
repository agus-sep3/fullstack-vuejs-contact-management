package service

import (
	"strconv"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/internal/repository"
	"github.com/agus-sep3/go-backend/pkg/logger"
	"github.com/agus-sep3/go-backend/pkg/validator"
)

// ContactService is the interface for contact service
type ContactService interface {
	Create(user *model.User, request *model.CreateContactRequest) (*model.ContactResponse, error)
	Get(user *model.User, contactID string) (*model.ContactResponse, error)
	Update(user *model.User, contactID string, request *model.UpdateContactRequest) (*model.ContactResponse, error)
	Delete(user *model.User, contactID string) error
	Search(user *model.User, request *model.SearchContactRequest) (*model.SearchContactResponse, error)
}

type contactService struct {
	ContactRepository repository.ContactRepository
}

// NewContactService creates a new contact service
func NewContactService(contactRepository repository.ContactRepository) ContactService {
	return &contactService{
		ContactRepository: contactRepository,
	}
}

// Create creates a new contact
func (s *contactService) Create(user *model.User, request *model.CreateContactRequest) (*model.ContactResponse, error) {
	// Validate request
	err := validator.Validate(request)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Create contact
	contact := &model.Contact{
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Email:     request.Email,
		Phone:     request.Phone,
		Username:  user.Username,
	}

	// Save contact
	id, err := s.ContactRepository.Save(contact)
	if err != nil {
		return nil, err
	}

	contact.ID = id

	// Return response
	return &model.ContactResponse{
		ID:        contact.ID,
		FirstName: contact.FirstName,
		LastName:  contact.LastName,
		Email:     contact.Email,
		Phone:     contact.Phone,
	}, nil
}

// Get gets a contact by ID
func (s *contactService) Get(user *model.User, contactID string) (*model.ContactResponse, error) {
	// Validate contact ID
	id, err := strconv.Atoi(contactID)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Invalid contact ID",
		}
	}

	// Find contact by ID
	contact, err := s.ContactRepository.FindByID(id, user.Username)
	if err != nil {
		logger.Error("Failed to find contact by ID", err)
		return nil, err
	}

	if contact == nil {
		return nil, &model.ResponseError{
			Status:  404,
			Message: "Contact is not found",
		}
	}

	// Return response
	return &model.ContactResponse{
		ID:        contact.ID,
		FirstName: contact.FirstName,
		LastName:  contact.LastName,
		Email:     contact.Email,
		Phone:     contact.Phone,
	}, nil
}

// Update updates a contact
func (s *contactService) Update(user *model.User, contactID string, request *model.UpdateContactRequest) (*model.ContactResponse, error) {
	// Validate request
	err := validator.Validate(request)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Validate contact ID
	id, err := strconv.Atoi(contactID)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Invalid contact ID",
		}
	}

	// Find contact by ID
	contact, err := s.ContactRepository.FindByID(id, user.Username)
	if err != nil {
		logger.Error("Failed to find contact by ID", err)
		return nil, err
	}

	if contact == nil {
		return nil, &model.ResponseError{
			Status:  404,
			Message: "Contact is not found",
		}
	}

	// Update contact
	contact.FirstName = request.FirstName
	contact.LastName = request.LastName
	contact.Email = request.Email
	contact.Phone = request.Phone

	// Save contact
	err = s.ContactRepository.Update(contact)
	if err != nil {
		return nil, err
	}

	// Return response
	return &model.ContactResponse{
		ID:        contact.ID,
		FirstName: contact.FirstName,
		LastName:  contact.LastName,
		Email:     contact.Email,
		Phone:     contact.Phone,
	}, nil
}

// Delete deletes a contact
func (s *contactService) Delete(user *model.User, contactID string) error {
	// Validate contact ID
	id, err := strconv.Atoi(contactID)
	if err != nil {
		return &model.ResponseError{
			Status:  400,
			Message: "Invalid contact ID",
		}
	}

	// Find contact by ID
	contact, err := s.ContactRepository.FindByID(id, user.Username)
	if err != nil {
		logger.Error("Failed to find contact by ID", err)
		return err
	}

	if contact == nil {
		return &model.ResponseError{
			Status:  404,
			Message: "Contact is not found",
		}
	}

	// Delete contact
	err = s.ContactRepository.Delete(id, user.Username)
	if err != nil {
		return err
	}

	return nil
}

// Search searches for contacts
func (s *contactService) Search(user *model.User, request *model.SearchContactRequest) (*model.SearchContactResponse, error) {
	// Validate request
	err := validator.Validate(request)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Set default values
	if request.Page < 1 {
		request.Page = 1
	}
	if request.Size < 1 {
		request.Size = 10
	}

	// Search contacts
	contacts, totalItems, err := s.ContactRepository.Search(user.Username, request)
	if err != nil {
		return nil, err
	}

	// Calculate total pages
	totalPages := totalItems / request.Size
	if totalItems%request.Size > 0 {
		totalPages++
	}

	// Create response
	var contactResponses []model.ContactResponse
	for _, contact := range contacts {
		contactResponses = append(contactResponses, model.ContactResponse{
			ID:        contact.ID,
			FirstName: contact.FirstName,
			LastName:  contact.LastName,
			Email:     contact.Email,
			Phone:     contact.Phone,
		})
	}

	return &model.SearchContactResponse{
		Data: contactResponses,
		Paging: model.Paging{
			Page:      request.Page,
			Size:      request.Size,
			TotalPage: totalPages,
			TotalItem: totalItems,
		},
	}, nil
}