package model

// User represents a user in the system
type User struct {
	Username string `json:"username" validate:"required,min=1,max=100"`
	Password string `json:"password,omitempty" validate:"required,min=6,max=100"`
	Name     string `json:"name" validate:"required,min=1,max=100"`
	Token    string `json:"token,omitempty"`
}

// UserResponse represents a user response without sensitive data
type UserResponse struct {
	Username string `json:"username"`
	Name     string `json:"name"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	Token string `json:"token"`
}

// UpdateUserRequest represents an update user request
type UpdateUserRequest struct {
	Name     string `json:"name" validate:"omitempty,min=1,max=100"`
	Password string `json:"password,omitempty" validate:"omitempty,min=6,max=100"`
}

// RegisterUserRequest represents a register user request
type RegisterUserRequest struct {
	Username string `json:"username" validate:"required,min=1,max=100"`
	Password string `json:"password" validate:"required,min=6,max=100"`
	Name     string `json:"name" validate:"required,min=1,max=100"`
}