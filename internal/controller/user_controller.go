package controller

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/internal/repository"
	"github.com/agus-sep3/go-backend/internal/service"
	"github.com/agus-sep3/go-backend/pkg/logger"
)

// UserController handles user-related HTTP requests
type UserController struct {
	UserService service.UserService
}

// NewUserController creates a new user controller
func NewUserController(db *sql.DB) *UserController {
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	return &UserController{
		UserService: userService,
	}
}

// Register handles user registration
func (c *UserController) Register(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request model.RegisterUserRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logger.Error("Failed to decode request body", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Register user
	response, err := c.UserService.Register(&request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Login handles user login
func (c *UserController) Login(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request model.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logger.Error("Failed to decode request body", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Login user
	response, err := c.UserService.Login(&request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Get handles getting current user
func (c *UserController) Get(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Get user
	response, err := c.UserService.Get(user.Username)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Update handles updating current user
func (c *UserController) Update(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Parse request body
	var request model.UpdateUserRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		logger.Error("Failed to decode request body", err)
		writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Update user
	response, err := c.UserService.Update(user.Username, &request)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: response,
	})
}

// Logout handles user logout
func (c *UserController) Logout(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := r.Context().Value("user").(*model.User)

	// Logout user
	err := c.UserService.Logout(user.Username)
	if err != nil {
		handleError(w, err)
		return
	}

	// Write response
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: "OK",
	})
}