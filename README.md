# Transaction Routine API

A robust REST API for managing customer accounts and financial transactions, built with Go, Gin, GORM, and SQLite.

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Technology Stack](#technology-stack)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [API Documentation](#api-documentation)
- [Database Schema](#database-schema)
- [Testing](#testing)
- [Development](#development)
- [Docker Deployment](#docker-deployment)
- [Makefile Commands](#makefile-commands)

## 🎯 Overview

This application manages customer accounts and their financial transactions. It implements a clean architecture with separation of concerns, following Go best practices and idiomatic patterns.

### Key Business Rules

- **Normal Purchase, Purchase with Installments, and Withdrawal**: Transactions are recorded with negative amounts
- **Credit Voucher**: Transactions are recorded with positive amounts
- Each transaction is associated with an account and an operation type
- All transactions are timestamped with their event date

## ✨ Features

- ✅ RESTful API endpoints for accounts and transactions
- ✅ Clean architecture with layered structure (handlers, services, repositories)
- ✅ Database migrations (up and down)
- ✅ Comprehensive test coverage
- ✅ Docker and Docker Compose support
- ✅ SQLite for simple deployment
- ✅ Makefile for common tasks
- ✅ Input validation and error handling
- ✅ GORM ORM for database operations
- ✅ Gin web framework for high performance

## 🛠 Technology Stack

- **Language**: Go 1.21
- **Web Framework**: Gin
- **ORM**: GORM
- **Database**: SQLite
- **Testing**: Testify
- **Containerization**: Docker, Docker Compose
- **Build Tool**: Make

## 📁 Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── handlers/                   # HTTP handlers (controllers)
│   │   ├── account_handler.go
│   │   └── transaction_handler.go
│   ├── models/                     # Domain models
│   │   ├── account.go
│   │   ├── operation_type.go
│   │   └── transaction.go
│   ├── repository/                 # Data access layer
│   │   ├── account_repository.go
│   │   └── transaction_repository.go
│   └── service/                    # Business logic layer
│       ├── account_service.go
│       └── transaction_service.go
├── pkg/
│   └── database/                   # Database connection
│       └── database.go
├── tests/                          # Test files
│   ├── account_handler_test.go
│   ├── account_service_test.go
│   ├── transaction_handler_test.go
│   └── transaction_service_test.go
├── docker-compose.yml              # Docker Compose configuration
├── Dockerfile                      # Docker image definition
├── Makefile                        # Build and deployment commands
├── go.mod                          # Go module definition
└── README.md                       # This file
```

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- Make (optional, but recommended)
- Docker and Docker Compose (for containerized deployment)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd visa_assament
```

2. Install dependencies:
```bash
make deps
# or
go mod download
```

3. Build the application:
```bash
make build
# or
CGO_ENABLED=1 go build -o bin/main ./cmd/api
```

4. Run the application:
```bash
make run
# or
./bin/main
```

The API will be available at `http://localhost:8080`

### Quick Start with Docker

The fastest way to get started:

```bash
# Build and start the application
make docker-up

# Or using docker-compose directly
docker-compose up -d
```

Access the API at `http://localhost:8080`

## 📚 API Documentation

### Base URL

```
http://localhost:8080
```

### Endpoints

#### Health Check

```http
GET /health
```

Response:
```json
{
  "status": "healthy"
}
```

#### Create Account

```http
POST /accounts
```

Request Body:
```json
{
  "document_number": "12345678900"
}
```

Response (201 Created):
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

#### Get Account

```http
GET /accounts/:accountId
```

Response (200 OK):
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```


#### Create Transaction

```http
POST /transactions
```

Request Body:
```json
{
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45
}
```

**Operation Types:**
- `1` - Normal Purchase (amount will be negative)
- `2` - Purchase with Installments (amount will be negative)
- `3` - Withdrawal (amount will be negative)
- `4` - Credit Voucher (amount will be positive)

Response (201 Created):
```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45,
  "event_date": "2026-04-06T10:32:07.7199222Z"
}
```

**Note**: The API automatically ensures the correct sign for amounts:
- For operation types 1, 2, 3 (purchases/withdrawals): amounts are converted to negative
- For operation type 4 (credit voucher): amounts are converted to positive

#### Get Transaction

```http
GET /transactions/:transactionId
```

Response (200 OK):
```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45,
  "event_date": "2026-04-06T10:32:07.7199222Z"
}
```


### Error Responses

All error responses follow this format:

```json
{
  "error": "Error message description"
}
```

Common HTTP status codes:
- `400 Bad Request` - Invalid input or missing required fields
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource already exists
- `500 Internal Server Error` - Server error

## 🗄 Database Schema

### Accounts Table

| Column          | Type    | Constraints           |
|-----------------|---------|----------------------|
| account_id      | INTEGER | PRIMARY KEY, AUTO INCREMENT |
| document_number | TEXT    | UNIQUE, NOT NULL      |
| created_at      | DATETIME| NOT NULL              |
| updated_at      | DATETIME| NOT NULL              |

### Operation Types Table

| Column             | Type    | Constraints           |
|--------------------|---------|----------------------|
| operation_type_id  | INTEGER | PRIMARY KEY           |
| description        | TEXT    | NOT NULL              |

Default data:
1. Normal Purchase
2. Purchase with installments
3. Withdrawal
4. Credit Voucher

### Transactions Table

| Column             | Type    | Constraints           |
|--------------------|---------|----------------------|
| transaction_id     | INTEGER | PRIMARY KEY, AUTO INCREMENT |
| account_id         | INTEGER | NOT NULL, FOREIGN KEY |
| operation_type_id  | INTEGER | NOT NULL, FOREIGN KEY |
| amount             | REAL    | NOT NULL              |
| event_date         | DATETIME| NOT NULL              |
| created_at         | DATETIME| NOT NULL              |

## 🧪 Testing

The project includes comprehensive unit and integration tests.

### Run All Tests

```bash
make test
# or
go test -v -race ./...
```

### Run Tests with Coverage

```bash
make test-coverage
# or
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

This will generate a `coverage.html` file that you can open in your browser.

### Test Structure

- **Service Tests**: Test business logic in isolation
- **Handler Tests**: Test HTTP endpoints with test database
- **Integration Tests**: Test the full request/response cycle

## 💻 Development

### Running in Development Mode

```bash
make dev
# or
GIN_MODE=debug go run ./cmd/api/main.go
```

This runs the application with:
- Debug logging enabled
- Auto-reload on changes (if using air or similar tools)

### Database Migrations

#### Run Migrations Up

```bash
make migrate-up
```

This will:
1. Create all tables
2. Seed operation types

#### Run Migrations Down

```bash
make migrate-down
```

This will drop all tables. **Warning: This will delete all data!**

### Code Quality

Format code:
```bash
make fmt
```

Run linter:
```bash
make lint
# Requires: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

Run vet:
```bash
make vet
```

Run all checks:
```bash
make check
```

## 🐳 Docker Deployment

### Using Docker Compose (Recommended)

Start the application:
```bash
docker-compose up -d
```

View logs:
```bash
docker-compose logs -f
```

Stop the application:
```bash
docker-compose down
```

### Using Docker Directly

Build image:
```bash
docker build -t transaction-routine:latest .
```

Run container:
```bash
docker run -p 8080:8080 \
  -e APP_PORT=8080 \
  -e DB_PATH=/root/data/transactions.db \
  -v $(pwd)/data:/root/data \
  transaction-routine:latest
```

## 📝 Makefile Commands

| Command              | Description                                |
|---------------------|--------------------------------------------|
| `make help`         | Display all available commands             |
| `make build`        | Build the application                      |
| `make run`          | Build and run the application              |
| `make dev`          | Run in development mode                    |
| `make test`         | Run all tests                              |
| `make test-coverage`| Run tests with coverage report             |
| `make clean`        | Clean build artifacts and database         |
| `make deps`         | Download dependencies                      |
| `make docker-build` | Build Docker image                         |
| `make docker-up`    | Start with Docker Compose                  |
| `make docker-down`  | Stop Docker Compose                        |
| `make docker-logs`  | View Docker logs                           |
| `make fmt`          | Format code                                |
| `make lint`         | Run linter                                 |
| `make vet`          | Run go vet                                 |
| `make check`        | Run all checks (fmt, vet, lint, test)      |

## 🏗 Architecture

The application follows **Clean Architecture** principles:

### Layers

1. **Handlers (Presentation Layer)**
   - HTTP request/response handling
   - Input validation
   - Response formatting

2. **Services (Business Logic Layer)**
   - Business rules implementation
   - Data validation
   - Transaction logic

3. **Repositories (Data Access Layer)**
   - Database operations
   - Data persistence
   - Query execution

4. **Models (Domain Layer)**
   - Data structures
   - Business entities
   - Validation rules

### Design Patterns

- **Repository Pattern**: Abstracts data access
- **Dependency Injection**: Services and handlers receive dependencies
- **Factory Pattern**: Used in repository and service creation

## 🔧 Configuration

Configuration is done via environment variables:

| Variable   | Default                     | Description                  |
|-----------|----------------------------|------------------------------|
| APP_PORT  | 8080                       | Application HTTP port        |
| DB_PATH   | ./data/transactions.db     | SQLite database file path    |
| GIN_MODE  | release                    | Gin mode (release/debug)     |

Create a `.env` file from the example:
```bash
cp .env.example .env
```

## 📄 License

This project is part of a technical assessment.

## 🤝 Contributing

This is a technical assessment project. Contributions are not expected.


---

**Built with ❤️ using Go, Gin, GORM, and SQLite**
