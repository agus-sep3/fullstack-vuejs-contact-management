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

// ContactController handles contact-related HTTP requests
type ContactController struct {
	ContactService service.ContactService
}

// NewContactController creates a new contact controller
func NewContactController(db *sql.DB) *ContactController {
	contactRepository := repository.NewContactRepository(db)
	contactService := service.NewContactService(contactRepository)
	return &ContactController{
		ContactService: contactService,
	}
}

// Create handles creating a new contact
func (c *ContactController) Create(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Parse request body
	var request model.CreateContactRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logger.Error("Failed to decode request body", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Create contact
	response, err := c.ContactService.Create(user, &request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Get handles getting a contact by ID
func (c *ContactController) Get(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]

	// Get contact
	response, err := c.ContactService.Get(user, contactID)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Update handles updating a contact
func (c *ContactController) Update(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]

	// Parse request body
	var request model.UpdateContactRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logger.Error("Failed to decode request body", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Update contact
	response, err := c.ContactService.Update(user, contactID, &request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Remove handles deleting a contact
func (c *ContactController) Remove(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get contact ID from URL
	vars := mux.Vars(r)
	contactID := vars["contactId"]

	// Delete contact
	err := c.ContactService.Delete(user, contactID)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: "OK",
	})
}

// Search handles searching for contacts
func (c *ContactController) Search(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get query parameters
	query := r.URL.Query()
	request := &model.SearchContactRequest{
		Name:  query.Get("name"),
		Email: query.Get("email"),
		Phone: query.Get("phone"),
	}

	// Parse page and size
	if query.Get("page") != "" {
		page, err := parseInt(query.Get("page"), 1)
		if err == nil {
			request.Page = page
		}
	}

	if query.Get("size") != "" {
		size, err := parseInt(query.Get("size"), 10)
		if err == nil {
			request.Size = size
		}
	}

	// Search contacts
	response, err := c.ContactService.Search(user, request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data:   response.Data,
		Paging: &response.Paging,
	})
}