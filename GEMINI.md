# Gin Vinyl API

A high-performance RESTful API for managing vinyl record collections, built with Go and the Gin Web Framework. This project demonstrates clean architecture principles, JWT authentication, and automated database management.

## 🚀 Project Overview

- **Framework**: [Gin Web Framework](https://gin-gonic.com/) for routing and middleware.
- **Database**: [GORM](https://gorm.io/) with [SQLite](https://sqlite.org/) for local development.
- **Authentication**: JWT-based security with role-based access control (RBAC).
- **Architecture**:
  - `app/`: Layered architecture containing handlers, services, and repositories.
    - `album/`: Core business logic for vinyl collection management.
    - `auth/`: Identity management and security enforcement.
    - `response/`: Standardized JSON response formatting.
    - `errors/`: Custom error handling logic.
    - `sanitize/`: Input validation and sanitization.
  - `database/`: Connection setup and schema migrations (`golang-migrate`).
  - `middleware/`: Global concerns like CORS, Rate Limiting, and Error Handling.
  - `cmd/`: Command-line tools (e.g., migration runner).

## 🛠 Building and Running

The project includes a `Makefile` to simplify common development tasks.

### Prerequisites

- Go 1.26.1+
- Make

### Setup and Development Commands

| Task | Command |
| :--- | :--- |
| **Install Dependencies** | `make deps` |
| **Run Migrations (Up)** | `make migrate-up` |
| **Run Migrations (Down)** | `make migrate-down` |
| **Start Server** | `make run` |
| **Run All Tests** | `make test` |
| **Clean Binaries/DB** | `make clean` |

The server defaults to `http://localhost:8080`.

## 📖 Development Conventions

### Routing and Handlers

- Routes are registered in package-specific `RegisterRoutes` functions (e.g., `app/album/router.go`).
- Use `router.Group` for versioning or applying middleware to specific endpoint sets.
- Handlers should utilize the `app/response` package for consistent API outputs.

### Authentication & Authorization

- Public routes: `/auth/register`, `/auth/login`.
- Protected routes: `/albums/*` (requires valid JWT).
- Admin routes: `PUT /albums/:id`, `DELETE /albums/:id` (requires "admin" role).
- JWT Secret can be configured via `JWT_SECRET` environment variable (defaults to a development secret).

### Error Handling

- Use the global `ErrorHandler` middleware to catch and format errors.
- Return specific error types from `app/errors` to trigger appropriate HTTP status codes.

### Testing

- Unit tests are co-located with source code (e.g., `*_test.go`).
- Use `make test` to ensure all components are functioning correctly.
- Manual testing can be performed using the `.http` files in the root directory.

### Database Migrations

- All schema changes must be implemented via SQL migration files in `database/migrations/`.
- Use `make migrate-up` to apply changes.
