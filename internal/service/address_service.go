package service

import (
	"strconv"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/internal/repository"
	"github.com/agus-sep3/go-backend/pkg/logger"
	"github.com/agus-sep3/go-backend/pkg/validator"
)

// AddressService is the interface for address service
type AddressService interface {
	Create(user *model.User, contactID string, request *model.CreateAddressRequest) (*model.AddressResponse, error)
	Get(user *model.User, contactID string, addressID string) (*model.AddressResponse, error)
	Update(user *model.User, contactID string, addressID string, request *model.UpdateAddressRequest) (*model.AddressResponse, error)
	Delete(user *model.User, contactID string, addressID string) error
	List(user *model.User, contactID string) ([]model.AddressResponse, error)
}

type addressService struct {
	AddressRepository repository.AddressRepository
	ContactRepository repository.ContactRepository
}

// NewAddressService creates a new address service
func NewAddressService(addressRepository repository.AddressRepository, contactRepository repository.ContactRepository) AddressService {
	return &addressService{
		AddressRepository: addressRepository,
		ContactRepository: contactRepository,
	}
}

// Create creates a new address
func (s *addressService) Create(user *model.User, contactID string, request *model.CreateAddressRequest) (*model.AddressResponse, error) {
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

	// Create address
	address := &model.Address{
		Street:     request.Street,
		City:       request.City,
		Province:   request.Province,
		Country:    request.Country,
		PostalCode: request.PostalCode,
		ContactID:  contact.ID,
	}

	// Save address
	id, err = s.AddressRepository.Save(address)
	if err != nil {
		return nil, err
	}

	address.ID = id

	// Return response
	return &model.AddressResponse{
		ID:         address.ID,
		Street:     address.Street,
		City:       address.City,
		Province:   address.Province,
		Country:    address.Country,
		PostalCode: address.PostalCode,
	}, nil
}

// Get gets an address by ID
func (s *addressService) Get(user *model.User, contactID string, addressID string) (*model.AddressResponse, error) {
	// Validate contact ID
	cid, err := strconv.Atoi(contactID)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Invalid contact ID",
		}
	}

	// Validate address ID
	aid, err := strconv.Atoi(addressID)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Invalid address ID",
		}
	}

	// Find contact by ID
	contact, err := s.ContactRepository.FindByID(cid, user.Username)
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

	// Find address by ID
	address, err := s.AddressRepository.FindByID(aid, contact.ID)
	if err != nil {
		logger.Error("Failed to find address by ID", err)
		return nil, err
	}

	if address == nil {
		return nil, &model.ResponseError{
			Status:  404,
			Message: "Address is not found",
		}
	}

	// Return response
	return &model.AddressResponse{
		ID:         address.ID,
		Street:     address.Street,
		City:       address.City,
		Province:   address.Province,
		Country:    address.Country,
		PostalCode: address.PostalCode,
	}, nil
}

// Update updates an address
func (s *addressService) Update(user *model.User, contactID string, addressID string, request *model.UpdateAddressRequest) (*model.AddressResponse, error) {
	// Validate request
	err := validator.Validate(request)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Validate contact ID
	cid, err := strconv.Atoi(contactID)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Invalid contact ID",
		}
	}

	// Validate address ID
	aid, err := strconv.Atoi(addressID)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Invalid address ID",
		}
	}

	// Find contact by ID
	contact, err := s.ContactRepository.FindByID(cid, user.Username)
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

	// Find address by ID
	address, err := s.AddressRepository.FindByID(aid, contact.ID)
	if err != nil {
		logger.Error("Failed to find address by ID", err)
		return nil, err
	}

	if address == nil {
		return nil, &model.ResponseError{
			Status:  404,
			Message: "Address is not found",
		}
	}

	// Update address
	address.Street = request.Street
	address.City = request.City
	address.Province = request.Province
	address.Country = request.Country
	address.PostalCode = request.PostalCode

	// Save address
	err = s.AddressRepository.Update(address)
	if err != nil {
		return nil, err
	}

	// Return response
	return &model.AddressResponse{
		ID:         address.ID,
		Street:     address.Street,
		City:       address.City,
		Province:   address.Province,
		Country:    address.Country,
		PostalCode: address.PostalCode,
	}, nil
}

// Delete deletes an address
func (s *addressService) Delete(user *model.User, contactID string, addressID string) error {
	// Validate contact ID
	cid, err := strconv.Atoi(contactID)
	if err != nil {
		return &model.ResponseError{
			Status:  400,
			Message: "Invalid contact ID",
		}
	}

	// Validate address ID
	aid, err := strconv.Atoi(addressID)
	if err != nil {
		return &model.ResponseError{
			Status:  400,
			Message: "Invalid address ID",
		}
	}

	// Find contact by ID
	contact, err := s.ContactRepository.FindByID(cid, user.Username)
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

	// Find address by ID
	address, err := s.AddressRepository.FindByID(aid, contact.ID)
	if err != nil {
		logger.Error("Failed to find address by ID", err)
		return err
	}

	if address == nil {
		return &model.ResponseError{
			Status:  404,
			Message: "Address is not found",
		}
	}

	// Delete address
	err = s.AddressRepository.Delete(aid, contact.ID)
	if err != nil {
		return err
	}

	return nil
}

// List lists addresses for a contact
func (s *addressService) List(user *model.User, contactID string) ([]model.AddressResponse, error) {
	// Validate contact ID
	cid, err := strconv.Atoi(contactID)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Invalid contact ID",
		}
	}

	// Find contact by ID
	contact, err := s.ContactRepository.FindByID(cid, user.Username)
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

	// Find addresses by contact ID
	addresses, err := s.AddressRepository.FindByContactID(contact.ID)
	if err != nil {
		return nil, err
	}

	// Create response
	var addressResponses []model.AddressResponse
	for _, address := range addresses {
		addressResponses = append(addressResponses, model.AddressResponse{
			ID:         address.ID,
			Street:     address.Street,
			City:       address.City,
			Province:   address.Province,
			Country:    address.Country,
			PostalCode: address.PostalCode,
		})
	}

	return addressResponses, nil
}