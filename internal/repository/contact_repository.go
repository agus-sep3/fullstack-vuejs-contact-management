package repository

import (
	"database/sql"
	"fmt"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/pkg/logger"
)

// ContactRepository is the interface for contact repository
type ContactRepository interface {
	Save(contact *model.Contact) (int, error)
	Update(contact *model.Contact) error
	Delete(contactID int, username string) error
	FindByID(contactID int, username string) (*model.Contact, error)
	Search(username string, request *model.SearchContactRequest) ([]model.Contact, int, error)
}

type contactRepository struct {
	DB *sql.DB
}

// NewContactRepository creates a new contact repository
func NewContactRepository(db *sql.DB) ContactRepository {
	return &contactRepository{
		DB: db,
	}
}

// Save saves a contact to the database
func (r *contactRepository) Save(contact *model.Contact) (int, error) {
	query := `INSERT INTO contacts(first_name, last_name, email, phone, username) VALUES(?, ?, ?, ?, ?)`
	result, err := r.DB.Exec(query, contact.FirstName, contact.LastName, contact.Email, contact.Phone, contact.Username)
	if err != nil {
		logger.Error("Failed to save contact", err)
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		logger.Error("Failed to get last insert ID", err)
		return 0, err
	}

	return int(id), nil
}

// Update updates a contact in the database
func (r *contactRepository) Update(contact *model.Contact) error {
	query := `UPDATE contacts SET first_name = ?, last_name = ?, email = ?, phone = ? WHERE id = ? AND username = ?`
	_, err := r.DB.Exec(query, contact.FirstName, contact.LastName, contact.Email, contact.Phone, contact.ID, contact.Username)
	if err != nil {
		logger.Error("Failed to update contact", err)
		return err
	}
	return nil
}

// Delete deletes a contact from the database
func (r *contactRepository) Delete(contactID int, username string) error {
	query := `DELETE FROM contacts WHERE id = ? AND username = ?`
	_, err := r.DB.Exec(query, contactID, username)
	if err != nil {
		logger.Error("Failed to delete contact", err)
		return err
	}
	return nil
}

// FindByID finds a contact by ID and username
func (r *contactRepository) FindByID(contactID int, username string) (*model.Contact, error) {
	query := `SELECT id, first_name, last_name, email, phone, username FROM contacts WHERE id = ? AND username = ?`
	row := r.DB.QueryRow(query, contactID, username)

	var contact model.Contact
	var lastName, email, phone sql.NullString
	err := row.Scan(&contact.ID, &contact.FirstName, &lastName, &email, &phone, &contact.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		logger.Error("Failed to find contact by ID", err)
		return nil, err
	}

	if lastName.Valid {
		contact.LastName = &lastName.String
	}
	if email.Valid {
		contact.Email = &email.String
	}
	if phone.Valid {
		contact.Phone = &phone.String
	}

	return &contact, nil
}

// Search searches for contacts
func (r *contactRepository) Search(username string, request *model.SearchContactRequest) ([]model.Contact, int, error) {
	// Default values
	if request.Page < 1 {
		request.Page = 1
	}
	if request.Size < 1 {
		request.Size = 10
	}

	// Build the query
	whereClause := "username = ?"
	params := []interface{}{username}

	if request.Name != "" {
		whereClause += " AND (first_name LIKE ? OR last_name LIKE ?)"
		searchName := "%" + request.Name + "%"
		params = append(params, searchName, searchName)
	}

	if request.Email != "" {
		whereClause += " AND email LIKE ?"
		params = append(params, "%"+request.Email+"%")
	}

	if request.Phone != "" {
		whereClause += " AND phone LIKE ?"
		params = append(params, "%"+request.Phone+"%")
	}

	// Count total items
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM contacts WHERE %s", whereClause)
	var totalItems int
	err := r.DB.QueryRow(countQuery, params...).Scan(&totalItems)
	if err != nil {
		logger.Error("Failed to count contacts", err)
		return nil, 0, err
	}

	// Get the data
	offset := (request.Page - 1) * request.Size
	dataQuery := fmt.Sprintf("SELECT id, first_name, last_name, email, phone, username FROM contacts WHERE %s ORDER BY id LIMIT ? OFFSET ?", whereClause)
	params = append(params, request.Size, offset)

	rows, err := r.DB.Query(dataQuery, params...)
	if err != nil {
		logger.Error("Failed to search contacts", err)
		return nil, 0, err
	}
	defer rows.Close()

	var contacts []model.Contact
	for rows.Next() {
		var contact model.Contact
		var lastName, email, phone sql.NullString
		err := rows.Scan(&contact.ID, &contact.FirstName, &lastName, &email, &phone, &contact.Username)
		if err != nil {
			logger.Error("Failed to scan contact row", err)
			return nil, 0, err
		}

		if lastName.Valid {
			contact.LastName = &lastName.String
		}
		if email.Valid {
			contact.Email = &email.String
		}
		if phone.Valid {
			contact.Phone = &phone.String
		}

		contacts = append(contacts, contact)
	}

	return contacts, totalItems, nil
}