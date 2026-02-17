# Infrastructure Layer

## Purpose
The **Infrastructure Layer** provides implementations for interfaces defined in the Domain/Usecase layers.

## Contents
- **Persistence**: Database implementations (Postgres, MongoDB).
- **External APIs**: Clients for 3rd party services (Stripe, Twilio).
- **System**: File system access, OS signals.

## Rules
- ✅ Implements interfaces from **Domain Layer**.
- ✅ Can depend on specific libraries/drivers (pgx, redis, etc).

## Example
```go
type PostgresUserRepository struct {
    db *pgxpool.Pool
}

func (p *PostgresUserRepository) Get(id string) *domain.User {
    // SQL queries
}
```
