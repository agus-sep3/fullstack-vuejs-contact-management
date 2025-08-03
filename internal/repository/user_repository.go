package repository

import (
	"database/sql"

	"github.com/agus-sep3/go-backend/internal/model"
	"github.com/agus-sep3/go-backend/pkg/logger"
)

// UserRepository is the interface for user repository
type UserRepository interface {
	Save(user *model.User) error
	Update(user *model.User) error
	FindByUsername(username string) (*model.User, error)
	FindByToken(token string) (*model.User, error)
}

type userRepository struct {
	DB *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{
		DB: db,
	}
}

// Save saves a user to the database
func (r *userRepository) Save(user *model.User) error {
	query := `INSERT INTO users(username, password, name, token) VALUES(?, ?, ?, ?)`
	_, err := r.DB.Exec(query, user.Username, user.Password, user.Name, user.Token)
	if err != nil {
		logger.Error("Failed to save user", err)
		return err
	}
	return nil
}

// Update updates a user in the database
func (r *userRepository) Update(user *model.User) error {
	query := `UPDATE users SET `
	var params []interface{}
	var fields []string

	if user.Name != "" {
		fields = append(fields, "name = ?")
		params = append(params, user.Name)
	}

	if user.Password != "" {
		fields = append(fields, "password = ?")
		params = append(params, user.Password)
	}

	if user.Token != "" || user.Token == "" { // Allow setting token to null
		fields = append(fields, "token = ?")
		params = append(params, user.Token)
	}

	if len(fields) == 0 {
		return nil
	}

	query += fields[0]
	for i := 1; i < len(fields); i++ {
		query += ", " + fields[i]
	}

	query += " WHERE username = ?"
	params = append(params, user.Username)

	_, err := r.DB.Exec(query, params...)
	if err != nil {
		logger.Error("Failed to update user", err)
		return err
	}
	return nil
}

// FindByUsername finds a user by username
func (r *userRepository) FindByUsername(username string) (*model.User, error) {
	query := `SELECT username, password, name, token FROM users WHERE username = ?`
	row := r.DB.QueryRow(query, username)

	var user model.User
	var token sql.NullString
	err := row.Scan(&user.Username, &user.Password, &user.Name, &token)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		logger.Error("Failed to find user by username", err)
		return nil, err
	}

	if token.Valid {
		user.Token = token.String
	}

	return &user, nil
}

// FindByToken finds a user by token
func (r *userRepository) FindByToken(token string) (*model.User, error) {
	query := `SELECT username, password, name, token FROM users WHERE token = ?`
	row := r.DB.QueryRow(query, token)

	var user model.User
	var dbToken sql.NullString
	err := row.Scan(&user.Username, &user.Password, &user.Name, &dbToken)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		logger.Error("Failed to find user by token", err)
		return nil, err
	}

	if dbToken.Valid {
		user.Token = dbToken.String
	}

	return &user, nil
}