# Delivery Layer

## Purpose
The **Delivery Layer** (Interface Adapters) is responsible for presenting data to the user/consumer and interpreting their inputs.

## Contents
- **HTTP Handlers**: REST API controllers.
- **Middleware**: Request processing (Auth, Logging).
- **Router**: URL routing configuration.
- **GRPC Handlers**: (Optional) gRPC implementations.

## Rules
- ✅ Depends on **Usecase Layer**.
- ✅ Handles transport-specific logic (HTTP status codes, JSON decoding).
- ⛔ Do NOT put business rules here.

## Example
```go
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Decode JSON
    // Call Usecase
    // Write JSON Response
}
```
