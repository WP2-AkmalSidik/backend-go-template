# Application Container

## Purpose
The **Application Container** is responsible for **Dependency Injection (Wiring)**.

## Responsibilities
- Initializing configuration.
- Initializing infrastructure (DB, Logger).
- Initializing repositories.
- Initializing usecases.
- Initializing handlers.
- Initializing routers.
- Wires everything together and returns a ready-to-run container.

## Why Manual DI?
Golang favors explicit code over magic. Manual wiring makes the dependency graph clear and compile-time safe.
