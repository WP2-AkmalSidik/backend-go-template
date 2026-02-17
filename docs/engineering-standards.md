# Enterprise Go Engineering Standards

This document outlines the mandatory engineering standards for all Go backend projects in the company. These standards are designed to ensure scalability, maintainability, and consistency across all services.

---

## 1. Global Folder Naming Standards

Consistency in folder and file naming is critical for cognitive load reduction.

### Mandatory Directories

| Directory | Purpose | Rules |
| :--- | :--- | :--- |
| `cmd/` | Application entry points. | One subdirectory per application (e.g., `cmd/server`, `cmd/worker`). |
| `internal/` | Private application code. | Cannot be imported by external projects. |
| `internal/domain/` | Enterprise Business Rules. | Pure Go. **NO** external dependencies. **NO** struct tags (ideally). |
| `internal/usecase/` | Application Business Rules. | Orchestration logic. Depends only on `domain`. |
| `internal/delivery/` | Interface Adapters. | HTTP/GRPC handlers, Middleware. |
| `internal/infrastructure/` | Frameworks & Drivers. | DB, Redis, External APIs implementation. |
| `internal/app/` | Bootstrap & Wiring. | Dependency Injection Container. |
| `pkg/` | Public Library Code. | Utilities reusable across projects (Logger, Errors). |
| `configs/` | Configuration files. | JSON/YAML/Env example templates. |
| `migrations/` | Database migrations. | SQL files, versioned. |
| `docs/` | Documentation. | API specs, Architecture decisions, Standards. |

### File Naming Conventions

Use `snake_case` for file names.

**Domain Layer (`internal/domain/`)**
- `entity.go`: Core business objects (e.g., `user.go`, `order.go`).
- `repository.go`: Interfaces for persistence (e.g., `user_repository.go` inside `domain` package).

**Usecase Layer (`internal/usecase/`)**
- `service.go`: Business logic implementation (e.g., `user_usecase.go`).

**Delivery Layer (`internal/delivery/http/`)**
- `handler.go`: HTTP handlers (e.g., `user_handler.go`).
- `router.go`: Route definitions.
- `middleware.go`: Middleware logic.

**Infrastructure Layer (`internal/infrastructure/`)**
- `repository_impl.go`: Implementation of domain repositories (e.g., `postgres_user_repository.go`).

---

## 2. Feature Structure (Clean Architecture)

Features must be strictly separated by layers. **Do NOT** group by feature (e.g., `feature/user/...`) unless the project is a modular monolith where modules are completely isolated. For standard microservices, use Layered Architecture.

### Example: Adding a `Vehicle` Feature

1.  **Domain**: Define `Vehicle` struct and `VehicleRepository` interface.
2.  **Infrastructure**: Implement `VehicleRepository` using Postgres.
3.  **Usecase**: Create `VehicleUsecase` service.
4.  **Delivery**: Create `VehicleHandler` and register routes.

---

## 3. Workflow: Adding a New Feature

Follow this rigorous step-by-step flow to ensure compliance.

**Step 1: Domain Definition**
- Create `internal/domain/vehicle.go`.
- Define the `Vehicle` struct.
- Define `VehicleRepository` interface.
- *Why?* Forces you to think about data and contracts first, without implementation details.

**Step 2: Usecase Implementation**
- Create `internal/usecase/vehicle_usecase.go`.
- Define `VehicleUsecase` struct with `VehicleRepository` dependency.
- Implement business logic methods.
- *Why?* Validates that the domain interface provides what is needed.

**Step 3: Infrastructure Implementation**
- Create `internal/infrastructure/postgres/vehicle_repository.go`.
- Implement the `VehicleRepository` interface.
- *Why?* Connects the business logic to the actual storage.

**Step 4: Delivery (Handler) Implementation**
- Create `internal/delivery/http/handler/vehicle_handler.go`.
- Inject `VehicleUsecase`.
- Map HTTP requests to Usecase methods.
- Map Usecase results/errors to HTTP responses.

**Step 5: Wiring (Dependency Injection)**
- Update `internal/app/container.go`.
- Initialize Repo, Usecase, and Handler.
- Inject dependencies manually.

**Step 6: Routing**
- Update `internal/delivery/http/router/router.go`.
- Register new routes.

**Step 7: Testing**
- Write unit tests for Usecase (mocking Repository).
- Write integration tests for Handler (optional but recommended).

---

## 4. Dependency Rules

**Strict Compliance Required.**

1.  **Domain** depend on **Nothing**.
2.  **Usecase** depends on **Domain**.
3.  **Delivery** depends on **Usecase** and **Domain**.
4.  **Infrastructure** depends on **Domain** (interfaces) and **Pkg** (config/logger).
5.  **App (Container)** depends on **Everyone**.

**Forbidden Imports:**
- ⛔ `domain` importing `infrastructure` (Circular dependency / abstraction leak).
- ⛔ `usecase` importing `delivery` (Buisness rules knowing about HTTP).
- ⛔ `infrastructure` importing `usecase` (Database knowing about business workflow).

---

## 5. Anti-Patterns (What NOT to do)

| Anti-Pattern | Explanation | Consequence |
| :--- | :--- | :--- |
| **Logic in Handler** | Writing business logic (e.g., calculations, validation) in HTTP handlers. | Cannot reuse logic (e.g., in CLI or gRPC). Hard to test. |
| **Direct DB in Handler** | Handler calling SQL queries directly. | Tight coupling. Impossible to swap DB. Violates SRP. |
| **Global State** | Using `var db *sql.DB` globally. | Race conditions. Testing nightmare. Hidden dependencies. |
| **Returning ORM Objects** | Returning `gorm.Model` or SQL-specific structs from Usecase. | Leaks implementation details to API surface. |
| **Context Ignoring** | Functions not accepting `context.Context`. | Cannot handle timeouts/cancellations effectively. |
| **Panic for Flow Control** | Using `panic` instead of returning errors. | Unpredictable behavior. Hard to debug. |

---

## 6. Code Review Checklist

Reviewers must reject PRs that fail any of these points.

- [ ] **Layering**: Does the Domain layer have zero external imports?
- [ ] **Interfaces**: Is the repository interaction done via interfaces defined in Domain?
- [ ] **Errors**: Are errors typed (AppError) and not just strings?
- [ ] **Context**: Is `ctx` passed from Handler -> Usecase -> Repo?
- [ ] **Config**: Are secrets loaded from config, not hardcoded?
- [ ] **DI**: Is the dependency injection done in `internal/app`?
- [ ] **Testing**: specific business logic scenarios are unit-tested?
- [ ] **Naming**: Do file names follow `snake_case` and match standards?

---
