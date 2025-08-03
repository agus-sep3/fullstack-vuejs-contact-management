package middleware

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/agus-sep3/go-backend/internal/repository"
	"github.com/agus-sep3/go-backend/pkg/logger"
)

// AuthMiddleware is a middleware that checks if the user is authenticated
func AuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get token from header
			token := r.Header.Get("Authorization")
			if token == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"errors":"Unauthorized"}`))
				return
			}

			// Find user by token
			userRepository := repository.NewUserRepository(db)
			user, err := userRepository.FindByToken(token)
			if err != nil {
				logger.Error("Failed to find user by token", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"errors":"Unauthorized"}`))
				return
			}

			if user == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"errors":"Unauthorized"}`))
				return
			}

			// Add user to context
			ctx := context.WithValue(r.Context(), "user", user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}