# Usecase Layer

## Purpose
The **Usecase Layer** acts as the Application Business Rules. It orchestrates the flow of data to and from the entities.

## Responsibilities
- Implementing business logic specific to the application.
- Orchestrating multiple domain entities.
- Calling repository interfaces to save/load data.

## Rules
- ✅ Depends ONLY on **Domain Layer**.
- ⛔ Should NOT depend on HTTP, Database implementation, or external frameworks.

## Example
```go
type UserUsecase struct {
    repo domain.UserRepository
}

func (uc *UserUsecase) Register(user *domain.User) error {
    // ... logic ...
    return uc.repo.Save(user)
}
```
