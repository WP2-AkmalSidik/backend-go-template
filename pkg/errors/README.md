# Global Error Handling

## Purpose
Provides a standardized error system for the entire application.

## Usage
```go
import "go-enterprise-template/pkg/errors"

// Return an error
return errors.NotFound("User not found")

// Map to HTTP Response (handled by middleware/handler helpers)
// 404 Not Found "User not found"
```

## Error Types
- `AppError`: Base struct with Code, Message, Status, and Cause.
- Helpers: `BadRequest`, `NotFound`, `InternalServerError`, etc.
