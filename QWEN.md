# Gin Vinyl API

## Project Overview

A RESTful API service built with Go, Gin framework, and GORM ORM for managing a vinyl album collection. The service uses SQLite as the database backend and provides endpoints for creating, retrieving, and querying albums with support for pagination and sorting.

### Tech Stack

- **Language:** Go 1.26.1
- **Web Framework:** Gin v1.12.0
- **ORM:** GORM v1.31.1
- **Database:** SQLite (via gorm.io/driver/sqlite v1.6.0)
- **Authentication:** JWT (via github.com/golang-jwt/jwt/v5)
- **Password Hashing:** bcrypt (via golang.org/x/crypto)
- **Testing:** testify (mocking and assertions)

### Architecture

```
gin-vinyl-api/
├── main.go                 # Application entry point, route definitions
├── database/
│   └── sqlite.go           # Database initialization and configuration
├── app/
│   ├── album/
│   │   ├── album.go        # HTTP handlers (GetAlbums, GetAlbumByID, PostAlbums, UpdateAlbum, DeleteAlbum)
│   │   ├── album_storage.go # Album model/struct definition
│   │   ├── repository.go   # GORM repository implementation + interface
│   │   ├── router.go       # Album route registration with auth middleware
│   │   └── album_test.go   # Unit tests with mocked repository
│   ├── auth/
│   │   ├── user.go         # User model and request/response structs
│   │   ├── repository.go   # UserRepository interface + GORM implementation
│   │   ├── service.go      # JWT token generation/validation + password hashing
│   │   ├── handler.go      # HTTP handlers (Register, Login, RefreshToken)
│   │   ├── middleware.go   # JWT auth middleware + role-based access control
│   │   ├── router.go       # Auth route registration
│   │   └── handler_test.go # Unit tests with mocked repository
│   ├── response/
│   │   └── response.go     # Standardized API response helpers (OK, Created, Fail)
│   ├── errors/
│   │   └── errors.go       # Application error types
│   └── sanitize/
│       └── sanitize.go     # Input sanitization utilities
├── middleware/
│   └── error_handler.go    # Global error handling middleware
├── album.db                # SQLite database file (auto-created)
├── go.mod / go.sum         # Go module dependencies
└── vendor/                 # Vendored dependencies
```

### API Endpoints

#### Authentication Endpoints (Public - No Auth Required)

| Method | Endpoint              | Description                    | Request Body                              |
|--------|-----------------------|--------------------------------|-------------------------------------------|
| POST   | `/auth/register`      | Create a new user account      | JSON: `username`, `password`              |
| POST   | `/auth/login`         | Login and receive JWT tokens   | JSON: `username`, `password`              |
| POST   | `/auth/refresh`       | Refresh access token           | JSON: `refresh_token`                     |

#### Album Endpoints (Protected - JWT Required)

| Method | Endpoint           | Description                        | Access   | Query Parameters                     |
|--------|--------------------|------------------------------------|----------|--------------------------------------|
| GET    | `/albums`          | List all albums with pagination   | Any role | `limit`, `offset`, `sort`, `order`   |
| GET    | `/albums/:id`      | Get a single album by ID          | Any role | -                                    |
| POST   | `/albums`          | Create a new album                | Any role | JSON: `id`, `title`, `artist`, `price` |
| PUT    | `/albums/:id`      | Update an album                   | **Admin only** | JSON: `title`, `artist`, `price`    |
| DELETE | `/albums/:id`      | Delete an album                   | **Admin only** | -                                    |

#### Authentication

All album endpoints require a valid JWT token in the `Authorization` header:

```
Authorization: Bearer <access_token>
```

**Token Response (from /auth/register or /auth/login):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJ...",
    "refresh_token": "eyJ..."
  }
}
```

- **Access Token:** Expires after 15 minutes. Used for API requests.
- **Refresh Token:** Expires after 7 days. Used to obtain a new access token via `/auth/refresh`.

#### User Roles

- **user:** Can read and create albums (GET, POST `/albums`)
- **admin:** Full CRUD access to albums (GET, POST, PUT, DELETE `/albums`)

#### Query Parameters for GET /albums

- **limit:** Number of results (default: 20, max: 100)
- **offset:** Pagination offset (default: 0)
- **sort:** Sort field (allowed: `title`, `artist`, `price`; default: `title`)
- **order:** Sort direction (allowed: `asc`, `desc`; default: `desc`)

#### Response Format

**Success Response:**
```json
{
  "success": true,
  "data": [...],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 100
  }
}
```

**Error Response:**
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Error description"
  }
}
```

## Building and Running

### Prerequisites

- Go 1.26.1 or later

### Run the Service

```bash
go run main.go
```

The server will start on `http://localhost:8080`.

### Configuration

- **DATABASE_PATH:** Environment variable to set custom SQLite path (default: `album.db` in project root)
- **JWT_SECRET:** Environment variable for JWT signing secret (default: `dev-secret-change-in-production` for development)

### Testing

```bash
go test ./...
```

Or run tests for a specific package:

```bash
go test ./app/album/
go test ./app/auth/
```

### Dependencies

Install or update dependencies:

```bash
go mod tidy
go mod download
```

## Development Conventions

### Project Structure

- **Handler-Repository Pattern:** HTTP handlers delegate to a repository interface, which is implemented by a GORM-backed struct. This enables easy mocking for tests. Used in both `album` and `auth` packages.
- **Centralized Response Handling:** All API responses use the standardized `response` package helpers (`OK`, `Created`, `Fail`) for consistent JSON structure.
- **Model Separation:** Model structs (e.g., `AlbumStorage`, `User`) serve as both database models (for GORM) and API models. Request structs (e.g., `RegisterRequest`, `LoginRequest`) separate API input from the domain model.
- **Authentication & Authorization:**
  - JWT tokens are issued via `/auth/register`, `/auth/login`, and `/auth/refresh`
  - `Authenticate()` middleware validates JWT tokens on protected routes
  - `RequireRole()` middleware enforces role-based access control (RBAC)
  - Album routes are split: read/create (any role) vs update/delete (admin only)

### Testing Practices

- Tests use the **mock pattern** via `testify/mock` to isolate handler logic from the database layer.
- Tests are organized as **table-driven subtests** using `t.Run()`.
- HTTP contexts are created using `gin.CreateTestContext()` with `httptest`.
- Assertions use `testify/assert` for clarity.

### Code Style

- Go standard formatting and conventions
- Dependency injection via `NewHandler()` and `NewAlbumRepo()` constructors
- Context propagation for database operations
- Input validation via Gin's `ShouldBindJSON`
