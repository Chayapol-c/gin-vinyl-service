# Gin Vinyl API

A follow-up to the official Gin [tutorial](https://go.dev/doc/tutorial/web-service-gin), building a high-performance RESTful API for managing vinyl record collections with [Go](https://golang.org/) and the [Gin Web Framework](https://gin-gonic.com/). Learning from steps created by [qwen-cli](https://qwen.ai/qwencode).

## 🚀 Features

- **RESTful Endpoints**: Standard CRUD operations for albums.
- **Database Integration**: Powered by GORM with SQLite for local development.
- **Migrations**: Automated database schema management.
- **Middleware**: Includes CORS, Rate Limiting, and Error Handling.
- **Authentication**: JWT-based authentication system.

## 🛠 Prerequisites

- [Go](https://golang.org/doc/install) (version 1.26.1 or higher)
- [Make](https://www.gnu.org/software/make/) (for utility commands)

## 🏗 Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/your-username/gin-vinyl-api.git
cd gin-vinyl-api
```

### 2. Install dependencies

```bash
make deps
```

### 3. Run migrations

```bash
make migrate-up
```

### 4. Start the server

```bash
make run
```

The server will be available at `http://localhost:8080`.

## 📖 Usage

### Makefile Commands

| Command | Description |
| :--- | :--- |
| `make build` | Build the application and migration binaries |
| `make run` | Build and run the server |
| `make test` | Run all unit tests |
| `make clean` | Remove binaries and local database file |
| `make migrate-up` | Apply database migrations |
| `make migrate-down` | Revert database migrations |

### API Endpoints

#### Albums

- `GET /albums`: List all albums (supports pagination and sorting)
- `GET /albums/:id`: Get a specific album by ID
- `POST /albums`: Create a new album

#### Auth

- `POST /register`: Register a new user
- `POST /login`: Authenticate and receive a JWT

## 🧪 Testing

You can run the tests using:

```bash
make test
```

Additionally, you can use the `.http` files located in the root directory with VS Code's "REST Client" extension to manual test endpoints.

## 📁 Project Structure

- `app/`: Application logic (handlers, services, repositories)
- `cmd/`: CLI entry points (migration tool)
- `database/`: Database connection and migration logic
- `middleware/`: Custom Gin middleware
- `main.go`: Main entry point
