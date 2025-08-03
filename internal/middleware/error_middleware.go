package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/pkg/logger"
)

// ErrorMiddleware is a middleware that handles errors
func ErrorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Panic recovered", nil)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				response := model.WebResponse{
					Errors: "Internal server error",
				}
				json.NewEncoder(w).Encode(response)
			}
		}()
		next.ServeHTTP(w, r)
	})
}