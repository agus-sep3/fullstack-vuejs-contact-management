package repository

import (
	"database/sql"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/pkg/logger"
)

// AddressRepository is the interface for address repository
type AddressRepository interface {
	Save(address *model.Address) (int, error)
	Update(address *model.Address) error
	Delete(addressID int, contactID int) error
	FindByID(addressID int, contactID int) (*model.Address, error)
	FindByContactID(contactID int) ([]model.Address, error)
}

type addressRepository struct {
	DB *sql.DB
}

// NewAddressRepository creates a new address repository
func NewAddressRepository(db *sql.DB) AddressRepository {
	return &addressRepository{
		DB: db,
	}
}

// Save saves an address to the database
func (r *addressRepository) Save(address *model.Address) (int, error) {
	query := `INSERT INTO addresses(street, city, province, country, postal_code, contact_id) VALUES(?, ?, ?, ?, ?, ?)`
	result, err := r.DB.Exec(query, address.Street, address.City, address.Province, address.Country, address.PostalCode, address.ContactID)
	if err != nil {
		logger.Error("Failed to save address", err)
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		logger.Error("Failed to get last insert ID", err)
		return 0, err
	}

	return int(id), nil
}

// Update updates an address in the database
func (r *addressRepository) Update(address *model.Address) error {
	query := `UPDATE addresses SET street = ?, city = ?, province = ?, country = ?, postal_code = ? WHERE id = ? AND contact_id = ?`
	_, err := r.DB.Exec(query, address.Street, address.City, address.Province, address.Country, address.PostalCode, address.ID, address.ContactID)
	if err != nil {
		logger.Error("Failed to update address", err)
		return err
	}
	return nil
}

// Delete deletes an address from the database
func (r *addressRepository) Delete(addressID int, contactID int) error {
	query := `DELETE FROM addresses WHERE id = ? AND contact_id = ?`
	_, err := r.DB.Exec(query, addressID, contactID)
	if err != nil {
		logger.Error("Failed to delete address", err)
		return err
	}
	return nil
}

// FindByID finds an address by ID and contact ID
func (r *addressRepository) FindByID(addressID int, contactID int) (*model.Address, error) {
	query := `SELECT id, street, city, province, country, postal_code, contact_id FROM addresses WHERE id = ? AND contact_id = ?`
	row := r.DB.QueryRow(query, addressID, contactID)

	var address model.Address
	var street, city, province sql.NullString
	err := row.Scan(&address.ID, &street, &city, &province, &address.Country, &address.PostalCode, &address.ContactID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		logger.Error("Failed to find address by ID", err)
		return nil, err
	}

	if street.Valid {
		address.Street = &street.String
	}
	if city.Valid {
		address.City = &city.String
	}
	if province.Valid {
		address.Province = &province.String
	}

	return &address, nil
}

// FindByContactID finds addresses by contact ID
func (r *addressRepository) FindByContactID(contactID int) ([]model.Address, error) {
	query := `SELECT id, street, city, province, country, postal_code, contact_id FROM addresses WHERE contact_id = ?`
	rows, err := r.DB.Query(query, contactID)
	if err != nil {
		logger.Error("Failed to find addresses by contact ID", err)
		return nil, err
	}
	defer rows.Close()

	var addresses []model.Address
	for rows.Next() {
		var address model.Address
		var street, city, province sql.NullString
		err := rows.Scan(&address.ID, &street, &city, &province, &address.Country, &address.PostalCode, &address.ContactID)
		if err != nil {
			logger.Error("Failed to scan address row", err)
			return nil, err
		}

		if street.Valid {
			address.Street = &street.String
		}
		if city.Valid {
			address.City = &city.String
		}
		if province.Valid {
			address.Province = &province.String
		}

		addresses = append(addresses, address)
	}

	return addresses, nil
}