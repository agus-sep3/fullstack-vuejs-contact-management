package database

import (
	"database/sql"
	"fmt"

	"github.com/agus-sep3/go-backend/internal/config"
	"github.com/agus-sep3/go-backend/pkg/logger"
	_ "github.com/go-sql-driver/mysql"
)

// NewMySQLConnection creates a new MySQL connection
func NewMySQLConnection(cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Test the connection
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	logger.Info("Connected to MySQL database")
	return db, nil
}