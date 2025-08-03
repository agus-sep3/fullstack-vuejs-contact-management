package service

import (
	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/internal/repository"
	"github.com/agus-sep3/go-backend/pkg/logger"
	"github.com/agus-sep3/go-backend/pkg/validator"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserService is the interface for user service
type UserService interface {
	Register(request *model.RegisterUserRequest) (*model.UserResponse, error)
	Login(request *model.LoginRequest) (*model.LoginResponse, error)
	Get(username string) (*model.UserResponse, error)
	Update(username string, request *model.UpdateUserRequest) (*model.UserResponse, error)
	Logout(username string) error
}

type userService struct {
	UserRepository repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepository repository.UserRepository) UserService {
	return &userService{
		UserRepository: userRepository,
	}
}

// Register registers a new user
func (s *userService) Register(request *model.RegisterUserRequest) (*model.UserResponse, error) {
	// Validate request
	err := validator.Validate(request)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Check if username already exists
	existingUser, err := s.UserRepository.FindByUsername(request.Username)
	if err != nil {
		logger.Error("Failed to find user by username", err)
		return nil, err
	}

	if existingUser != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: "Username already exists",
		}
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		logger.Error("Failed to hash password", err)
		return nil, err
	}

	// Create user
	user := &model.User{
		Username: request.Username,
		Password: string(hashedPassword),
		Name:     request.Name,
	}

	// Save user
	err = s.UserRepository.Save(user)
	if err != nil {
		return nil, err
	}

	// Return response
	return &model.UserResponse{
		Username: user.Username,
		Name:     user.Name,
	}, nil
}

// Login logs in a user
func (s *userService) Login(request *model.LoginRequest) (*model.LoginResponse, error) {
	// Validate request
	err := validator.Validate(request)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Find user by username
	user, err := s.UserRepository.FindByUsername(request.Username)
	if err != nil {
		logger.Error("Failed to find user by username", err)
		return nil, err
	}

	if user == nil {
		return nil, &model.ResponseError{
			Status:  401,
			Message: "Username or password wrong",
		}
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password))
	if err != nil {
		return nil, &model.ResponseError{
			Status:  401,
			Message: "Username or password wrong",
		}
	}

	// Generate token
	token := uuid.New().String()

	// Update user with token
	user.Token = token
	err = s.UserRepository.Update(user)
	if err != nil {
		return nil, err
	}

	// Return response
	return &model.LoginResponse{
		Token: token,
	}, nil
}

// Get gets a user by username
func (s *userService) Get(username string) (*model.UserResponse, error) {
	// Validate username
	err := validator.ValidateVar(username, "required")
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Find user by username
	user, err := s.UserRepository.FindByUsername(username)
	if err != nil {
		logger.Error("Failed to find user by username", err)
		return nil, err
	}

	if user == nil {
		return nil, &model.ResponseError{
			Status:  404,
			Message: "User is not found",
		}
	}

	// Return response
	return &model.UserResponse{
		Username: user.Username,
		Name:     user.Name,
	}, nil
}

// Update updates a user
func (s *userService) Update(username string, request *model.UpdateUserRequest) (*model.UserResponse, error) {
	// Validate request
	err := validator.Validate(request)
	if err != nil {
		return nil, &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Find user by username
	user, err := s.UserRepository.FindByUsername(username)
	if err != nil {
		logger.Error("Failed to find user by username", err)
		return nil, err
	}

	if user == nil {
		return nil, &model.ResponseError{
			Status:  404,
			Message: "User is not found",
		}
	}

	// Update user
	if request.Name != "" {
		user.Name = request.Name
	}

	if request.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			logger.Error("Failed to hash password", err)
			return nil, err
		}
		user.Password = string(hashedPassword)
	}

	// Save user
	err = s.UserRepository.Update(user)
	if err != nil {
		return nil, err
	}

	// Return response
	return &model.UserResponse{
		Username: user.Username,
		Name:     user.Name,
	}, nil
}

// Logout logs out a user
func (s *userService) Logout(username string) error {
	// Validate username
	err := validator.ValidateVar(username, "required")
	if err != nil {
		return &model.ResponseError{
			Status:  400,
			Message: err.Error(),
		}
	}

	// Find user by username
	user, err := s.UserRepository.FindByUsername(username)
	if err != nil {
		logger.Error("Failed to find user by username", err)
		return err
	}

	if user == nil {
		return &model.ResponseError{
			Status:  404,
			Message: "User is not found",
		}
	}

	// Update user with empty token
	user.Token = ""
	err = s.UserRepository.Update(user)
	if err != nil {
		return err
	}

	return nil
}