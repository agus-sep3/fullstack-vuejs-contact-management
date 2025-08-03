package model

// Contact represents a contact in the system
type Contact struct {
	ID        int     `json:"id"`
	FirstName string  `json:"first_name" validate:"required,min=1,max=100"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,max=100"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email,max=200"`
	Phone     *string `json:"phone,omitempty" validate:"omitempty,max=20"`
	Username  string  `json:"-"`
}

// ContactResponse represents a contact response
type ContactResponse struct {
	ID        int     `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  *string `json:"last_name,omitempty"`
	Email     *string `json:"email,omitempty"`
	Phone     *string `json:"phone,omitempty"`
}

// CreateContactRequest represents a create contact request
type CreateContactRequest struct {
	FirstName string  `json:"first_name" validate:"required,min=1,max=100"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,max=100"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email,max=200"`
	Phone     *string `json:"phone,omitempty" validate:"omitempty,max=20"`
}

// UpdateContactRequest represents an update contact request
type UpdateContactRequest struct {
	FirstName string  `json:"first_name" validate:"required,min=1,max=100"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,max=100"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email,max=200"`
	Phone     *string `json:"phone,omitempty" validate:"omitempty,max=20"`
}

// SearchContactRequest represents a search contact request
type SearchContactRequest struct {
	Name  string `json:"name,omitempty" validate:"omitempty"`
	Email string `json:"email,omitempty" validate:"omitempty"`
	Phone string `json:"phone,omitempty" validate:"omitempty"`
	Page  int    `json:"page,omitempty" validate:"omitempty,min=1"`
	Size  int    `json:"size,omitempty" validate:"omitempty,min=1,max=100"`
}

// Paging represents pagination information
type Paging struct {
	Page      int `json:"page"`
	Size      int `json:"size"`
	TotalPage int `json:"total_page"`
	TotalItem int `json:"total_item"`
}

// SearchContactResponse represents a search contact response
type SearchContactResponse struct {
	Data   []ContactResponse `json:"data"`
	Paging Paging            `json:"paging"`
}