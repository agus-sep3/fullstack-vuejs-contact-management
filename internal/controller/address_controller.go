package controller

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/internal/repository"
	"github.com/agus-sep3/go-backend/internal/service"
	"github.com/agus-sep3/go-backend/pkg/logger"
	"github.com/gorilla/mux"
)

// AddressController handles address-related HTTP requests
type AddressController struct {
	AddressService service.AddressService
}

// NewAddressController creates a new address controller
func NewAddressController(db *sql.DB) *AddressController {
	addressRepository := repository.NewAddressRepository(db)
	contactRepository := repository.NewContactRepository(db)
	addressService := service.NewAddressService(addressRepository, contactRepository)
	return &AddressController{
		AddressService: addressService,
	}
}

// Create handles creating a new address
func (c *AddressController) Create(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]

	// Parse request body
	var request model.CreateAddressRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logger.Error("Failed to decode request body", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Create address
	response, err := c.AddressService.Create(user, contactID, &request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Get handles getting an address by ID
func (c *AddressController) Get(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID and address ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]
	addressID := vars["addressId"]

	// Get address
	response, err := c.AddressService.Get(user, contactID, addressID)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Update handles updating an address
func (c *AddressController) Update(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID and address ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]
	addressID := vars["addressId"]

	// Parse request body
	var request model.UpdateAddressRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logger.Error("Failed to decode request body", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Update address
	response, err := c.AddressService.Update(user, contactID, addressID, &request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Remove handles deleting an address
func (c *AddressController) Remove(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID and address ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]
	addressID := vars["addressId"]

	// Delete address
	err := c.AddressService.Delete(user, contactID, addressID)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: "OK",
	})
}

// List handles listing addresses for a contact
func (c *AddressController) List(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]

	// List addresses
	response, err := c.AddressService.List(user, contactID)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}