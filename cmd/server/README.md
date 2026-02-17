# Server Entrypoint

## Purpose
This directory contains the main application entrypoint.

## Usage
Run the server:
```bash
go run cmd/server/main.go
```

## Contents
- **main.go**: Responsible for bootstrapping the application, initializing the internal/app container, and handling graceful shutdown.
