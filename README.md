# Go Backend for Contact Management

This is a Go implementation of the Contact Management API, replicating the functionality of the original Node.js backend.

## Features

- User registration and authentication
- Contact management (CRUD operations)
- Address management for contacts (CRUD operations)
- MySQL database integration
- JWT-like authentication using UUID tokens

## Technologies Used

- Go 1.19+
- Gorilla Mux for routing
- MySQL for database
- go-playground/validator for request validation
- Viper for configuration management
- CORS support

## Project Structure

```
go-backend/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration
│   ├── controller/             # HTTP controllers
│   ├── middleware/             # HTTP middleware
│   ├── model/                  # Data models
│   ├── repository/             # Database repositories
│   ├── service/                # Business logic
│   └── validation/             # Request validation
├── pkg/
│   ├── database/               # Database connection
│   ├── logger/                 # Logging utilities
│   └── validator/              # Validation utilities
├── config.yaml                 # Configuration file
├── Dockerfile                  # Docker build file
├── docker-compose.yml          # Docker Compose file
└── go.mod                      # Go module file
```

## Getting Started

### Prerequisites

- Go 1.19 or higher
- MySQL 8.0 or higher

### Running Locally

1. Clone the repository
2. Configure the database in `config.yaml`
3. Run the application:

```bash
go run cmd/main.go
```

### Using Docker

```bash
docker-compose up -d
```

## API Endpoints

### Public Endpoints

- `POST /api/users` - Register a new user
- `POST /api/users/login` - Login
- `GET /ping` - Health check

### Protected Endpoints (require Authorization header)

#### User API
- `GET /api/users/current` - Get current user
- `PATCH /api/users/current` - Update current user
- `DELETE /api/users/logout` - Logout

#### Contact API
- `POST /api/contacts` - Create a new contact
- `GET /api/contacts/:contactId` - Get a contact
- `PUT /api/contacts/:contactId` - Update a contact
- `DELETE /api/contacts/:contactId` - Delete a contact
- `GET /api/contacts` - Search contacts

#### Address API
- `POST /api/contacts/:contactId/addresses` - Create a new address
- `GET /api/contacts/:contactId/addresses/:addressId` - Get an address
- `PUT /api/contacts/:contactId/addresses/:addressId` - Update an address
- `DELETE /api/contacts/:contactId/addresses/:addressId` - Delete an address
- `GET /api/contacts/:contactId/addresses` - List addresses for a contact