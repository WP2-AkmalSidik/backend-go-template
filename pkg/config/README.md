# Configuration

## Purpose
Loads application configuration from environment variables and `.env` files.

## Usage
```go
cfg, err := config.Load()
fmt.Println(cfg.Database.Host)
```

## Supported Variables
See `.env.example` for a full list of supported environment variables.
