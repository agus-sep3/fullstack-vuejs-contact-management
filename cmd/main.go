package main

import (
	"fmt"
	"net/http"

	"github.com/agus-sep3/go-backend/internal/config"
	"github.com/agus-sep3/go-backend/internal/controller"
	"github.com/agus-sep3/go-backend/internal/middleware"
	"github.com/agus-sep3/go-backend/pkg/database"
	"github.com/agus-sep3/go-backend/pkg/logger"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	// Initialize configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatal("Failed to load configuration", err)
	}

	// Initialize database
	db, err := database.NewMySQLConnection(cfg)
	if err != nil {
		logger.Fatal("Failed to connect to database", err)
	}
	defer db.Close()

	// Initialize router
	router := mux.NewRouter()

	// Initialize controllers
	userController := controller.NewUserController(db)
	contactController := controller.NewContactController(db)
	addressController := controller.NewAddressController(db)
	healthController := controller.NewHealthController()

	// Public routes
	router.HandleFunc("/api/users", userController.Register).Methods("POST")
	router.HandleFunc("/api/users/login", userController.Login).Methods("POST")
	router.HandleFunc("/ping", healthController.Ping).Methods("GET")

	// Protected routes
	apiRouter := router.PathPrefix("").Subrouter()
	apiRouter.Use(middleware.AuthMiddleware(db))

	// User API
	apiRouter.HandleFunc("/api/users/current", userController.Get).Methods("GET")
	apiRouter.HandleFunc("/api/users/current", userController.Update).Methods("PATCH")
	apiRouter.HandleFunc("/api/users/logout", userController.Logout).Methods("DELETE")

	// Contact API
	apiRouter.HandleFunc("/api/contacts", contactController.Create).Methods("POST")
	apiRouter.HandleFunc("/api/contacts/{contactId}", contactController.Get).Methods("GET")
	apiRouter.HandleFunc("/api/contacts/{contactId}", contactController.Update).Methods("PUT")
	apiRouter.HandleFunc("/api/contacts/{contactId}", contactController.Remove).Methods("DELETE")
	apiRouter.HandleFunc("/api/contacts", contactController.Search).Methods("GET")

	// Address API
	apiRouter.HandleFunc("/api/contacts/{contactId}/addresses", addressController.Create).Methods("POST")
	apiRouter.HandleFunc("/api/contacts/{contactId}/addresses/{addressId}", addressController.Get).Methods("GET")
	apiRouter.HandleFunc("/api/contacts/{contactId}/addresses/{addressId}", addressController.Update).Methods("PUT")
	apiRouter.HandleFunc("/api/contacts/{contactId}/addresses/{addressId}", addressController.Remove).Methods("DELETE")
	apiRouter.HandleFunc("/api/contacts/{contactId}/addresses", addressController.List).Methods("GET")

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   cfg.CORS.AllowedOrigins,
		AllowedMethods:   cfg.CORS.AllowedMethods,
		AllowedHeaders:   cfg.CORS.AllowedHeaders,
		AllowCredentials: true,
	})
	handler := c.Handler(router)

	// Add error middleware
	handler = middleware.ErrorMiddleware(handler)

	// Start server
	logger.Info(fmt.Sprintf("Server started on port %d", cfg.App.Port))
	err = http.ListenAndServe(fmt.Sprintf(":%d", cfg.App.Port), handler)
	if err != nil {
		logger.Fatal("Failed to start server", err)
	}
}