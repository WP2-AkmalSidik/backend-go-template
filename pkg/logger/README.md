# Logger

## Purpose
Provides structured logging for the application using `log/slog`.

## Usage
```go
import "go-enterprise-template/pkg/logger"

log.Info("Starting server", "port", 8080)
log.Error("Database failed", "error", err)
```

## Features
- JSON output for production.
- Context-aware (Request ID support planned).
