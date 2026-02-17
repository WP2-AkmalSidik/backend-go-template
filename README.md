# Go Enterprise Backend Template

A production-ready, scalable, and maintainable Go backend template following **Clean Architecture** and **Domain-Driven Design (DDD)** principles.

## 🚀 Features

- **Clean Architecture**: Strict separation of concerns (Domain, Usecase, Delivery, Infrastructure).
- **Dependency Injection**: Manual DI (no reflection-heavy frameworks) for clear component wiring.
- **Global Error Handling**: Centralized error management with internal codes and HTTP status mapping.
- **Observability**: Structured logging (slog), Request ID propagation, and Health checks.
- **Database**: PostgreSQL with `pgx` pool, migrations, and repository pattern.
- **Configuration**: Environment-based config loading using `.env`.
- **Docker Ready**: Optimized Dockerfile and `docker-compose` setup.

## 📂 Project Structure

```
.
├── cmd/
│   └── server/          # Application entrypoint
├── internal/
│   ├── app/             # Dependency Injection Container (Wiring)
│   ├── domain/          # Enterprise Business Rules (Entities & Interfaces)
│   ├── usecase/         # Application Business Rules (Service Layer)
│   ├── delivery/        # Interface Adapters (HTTP Handlers, Middleware)
│   └── infrastructure/  # Frameworks & Drivers (Database, External APIs)
├── pkg/                 # Public Libraries (Errors, Logger, Config)
├── configs/             # Configuration files
├── migrations/          # Database migrations
└── docker-compose.yml   # Local development environment
```

## 🛠️ Getting Started

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- PostgreSQL (if running locally without Docker)

### Running Locally (Docker)

1. **Clone the repository**
   ```bash
   git clone <repo-url>
   cd go-enterprise-template
   ```

2. **Setup Environment**
   ```bash
   cp .env.example .env
   ```

3. **Start Application**
   ```bash
   docker-compose up --build
   ```
   The server will start at `http://localhost:8080`.

### Running Locally (Manual)

1. **Start PostgreSQL**
   Ensure Postgres is running and update `.env` with credentials.

2. **Run Migrations**
   (You can use `golang-migrate` or manually apply SQL files in `migrations/`)

3. **Run Server**
   ```bash
   go run cmd/server/main.go
   ```

## 📐 Architecture Flow

```
Request -> Middleware -> Router -> Handler -> Usecase -> Domain/Repo -> Infrastructure (DB)
```

- **Domain**: Pure business logic and interfaces. Depends on nothing.
- **Usecase**: Orchestrates domain objects. Depends on Domain.
- **Handler**: Handles HTTP requests. Depends on Usecase.
- **Infrastructure**: Implements Domain interfaces. Depends on Domain.
- **App (Container)**: Wires everything together.

## 📝 How to Add New Features

1. **Domain**: Define Entity and Repository Interface in `internal/domain`.
2. **Infrastructure**: Implement Repository Interface in `internal/infrastructure`.
3. **Usecase**: Create Service Logic in `internal/usecase`.
4. **Delivery**: Create Handler and Register Route in `internal/delivery`.
5. **Wiring**: Add to `Container` in `internal/app/container.go`.

## 🛡️ Error Handling

Use `pkg/errors` to create errors. The middleware will automatically format them to JSON.

```go
return errors.NotFound("User not found")
return errors.BadRequest("Invalid input")
```

## 📊 Observability

Structured logs are enabled by default.

```go
log.Info("Something happened", "user_id", id)
```

## 📜 License

MIT
