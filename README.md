# 🛒 Project BE

A production-ready backend service for project management built with Go and Clean Architecture principles.

---

## 📋 Description

project BE is a RESTful API service that handles end-to-end project processes including user management, supplier management, company management, purchase orders, approval matrix, and more. Built with scalability and maintainability in mind using Clean Architecture patterns.

---

## 🛠️ Tech Stack

| Category         | Technology              |
| ---------------- | ----------------------- |
| Language         | Go 1.22                 |
| Framework        | Fiber v2                |
| Database         | PostgreSQL              |
| Query Builder    | Squirrel                |
| DB Scanner       | Scany                   |
| DB Driver        | pgx v5                  |
| Logger           | Zap + ECS Format        |
| Validation       | go-playground/validator |
| Authentication   | JWT (golang-jwt)        |
| Containerization | Docker + Docker Compose |
| Live Reload      | Air                     |

---

## 📁 Project Structure

```
project-be/
├── main.go                        # Entry point
│
├── http/
│   ├── handler/
│   │   ├── user/
│   │   │   ├── handler.go         # Handler methods
│   │   │   └── route.go           # Domain routes
│   │   ├── supplier/
│   │   ├── company/
│   │   └── ...                    # One folder per domain
│   ├── middleware/
│   │   ├── auth_middleware.go     # JWT authentication
│   │   ├── logger_middleware.go   # Request ID & logging
│   │   └── recovery_middleware.go
│   ├── http.go                    # Fiber setup & app struct
│   ├── router.go                  # Gateway, register all routes
│   └── response.go                # Response helper
│
├── internal/
│   ├── bootstrap/
│   │   ├── db.go                  # DB connection & transactor
│   │   ├── repository.go          # Initialize all repositories
│   │   ├── service.go             # Initialize all services
│   │   └── handler.go             # Initialize all handlers
│   ├── entity/                    # DB table structs
│   ├── model/                     # Request & response structs
│   ├── repository/                # DB queries (interface + impl)
│   ├── service/                   # Business logic (interface + impl)
│   └── types/                     # Custom types & constants
│
├── pkg/
│   ├── db/                        # PostgreSQL connection
│   ├── email/                     # Email integration
│   ├── exceptions/                # Custom error types
│   ├── fileupload/                # File upload helper
│   ├── jwtutils/                  # JWT utilities
│   ├── logger/                    # Zap ECS logger
│   ├── transactor/                # DB transaction manager
│   ├── utils/                     # Global helper functions
│   └── validator/                 # Request validator
│
├── uploads/                       # Uploaded files
├── .air.toml                      # Live reload config
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── README.md
```

---

## ⚙️ Environment Variables

Copy `.env.example` to `.env` and fill in the values:

```env
# App
APP_NAME=project-be
APP_ENV=development         # development | production
APP_VERSION=1.0.0

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=secret
DB_NAME=project
DB_SSLMODE=disable

# JWT
JWT_SECRET=your-secret-key
```

---

## 🚀 Getting Started

### Prerequisites

Make sure you have the following installed:

- [Go 1.22+](https://golang.org/dl/)
- [Docker & Docker Compose](https://docs.docker.com/get-docker/)
- [Air](https://github.com/air-verse/air) — for live reload
- [golang-migrate](https://github.com/golang-migrate/migrate) — for database migrations

### Installation

**1. Clone the repository**

```bash
git clone https://github.com/your-org/project-be.git
cd project-be
```

**2. Install dependencies**

```bash
go mod download
```

**3. Setup environment**

```bash
cp .env.example .env
# Edit .env with your configuration
```

**4. Run database**

```bash
make docker-up
```

**5. Run migrations**

```bash
make migrate-up
```

### Running the App

```bash
# Development with live reload
make dev

# Development without live reload
make run

# Production build
make build
make start
```

### Running with Docker

```bash
# Start all services
make docker-up

# View logs
make docker-logs

# Stop all services
make docker-down
```

---

## 📦 Makefile Commands

| Command                           | Description                |
| --------------------------------- | -------------------------- |
| `make run`                        | Run without live reload    |
| `make dev`                        | Run with live reload (Air) |
| `make build`                      | Build binary               |
| `make start`                      | Build & run binary         |
| `make docker-up`                  | Start Docker containers    |
| `make docker-down`                | Stop Docker containers     |
| `make docker-logs`                | Follow container logs      |
| `make migrate-up`                 | Run migrations up          |
| `make migrate-down`               | Run migrations down        |
| `make migrate-create name=<name>` | Create new migration       |
| `make test`                       | Run tests                  |
| `make lint`                       | Run linter                 |
| `make tidy`                       | Tidy & vendor modules      |

---

## 🏗️ Architecture

This project follows **Clean Architecture** principles with clear separation of concerns:

```
Request
  → Middleware     (auth, logger, recovery)
  → Handler        (parse request, validate)
  → Service        (business logic)
  → Repository     (database queries)
  → Response       (return to client)
```

**Dependency Rule** — dependencies only flow inward:

```
Handler → Service → Repository → Entity
```

---

## 📝 License

This project is proprietary and confidential.
