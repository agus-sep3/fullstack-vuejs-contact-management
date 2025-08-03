package controller

import (
	"net/http"

	"github.com/agus-sep3/go-backend/internal/model"
)

// HealthController handles health-related HTTP requests
type HealthController struct{}

// NewHealthController creates a new health controller
func NewHealthController() *HealthController {
	return &HealthController{}
}

// Ping handles ping requests
func (c *HealthController) Ping(w http.ResponseWriter, r *http.Request) {
	writeResponse(w, http.StatusOK, model.WebResponse{
		Data: "pong",
	})
}