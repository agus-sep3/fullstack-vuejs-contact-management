package controller

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/pkg/logger"
)

// writeResponse writes a JSON response
func writeResponse(w http.ResponseWriter, status int, response model.WebResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		logger.Error("Failed to encode response", err)
	}
}

// writeErrorResponse writes an error response
func writeErrorResponse(w http.ResponseWriter, status int, message string) {
	writeResponse(w, status, model.WebResponse{
		Errors: message,
	})
}

// handleError handles errors
func handleError(w http.ResponseWriter, err error) {
	if responseErr, ok := err.(*model.ResponseError); ok {
		writeErrorResponse(w, responseErr.Status, responseErr.Message)
	} else {
		logger.Error("Internal server error", err)
		writeErrorResponse(w, http.StatusInternalServerError, "Internal server error")
	}
}

// parseInt parses a string to an integer
func parseInt(s string, defaultValue int) (int, error) {
	if s == "" {
		return defaultValue, nil
	}
	return strconv.Atoi(s)
}