# Domain Layer

## Purpose
The **Domain Layer** is the core of the application. It contains the Enterprise Business Rules.

## Contents
- **Entities**: Structs representing business objects (e.g., `User`, `Order`).
- **Repository Interfaces**: Contracts for data persistence.
- **Service Interfaces**: Contracts for external services.
- **Value Objects**: Immutable objects defined by their attributes.

## Rules
- ⛔ **NO** dependencies on other layers (Infrastructure, specific frameworks).
- ⛔ **NO** struct tags like `json:"..."` (ideally, but often pragmatic to keep them).
- ✅ **Pure Go** code.

## Example
```go
type User struct {
    ID   string
    Name string
}

type UserRepository interface {
    Get(ctx context.Context, id string) (*User, error)
}
```
