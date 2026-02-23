# Changelog

Date: 2026-02-20
Branch: `improve-scalability`

## Context

This update is a full refactor and feature completion pass for the hiring assessment.  
The goal was to move from a minimal monolithic layout to a production-leaning, testable, and maintainable service design while keeping the required API behavior.

## What Changed

### 1. Project architecture refactor

- Reorganized code from legacy `app/` and `models/` layout into layered modules under `internal/`:
  - `internal/api/http` (handlers, middleware, helpers)
  - `internal/services`
  - `internal/repository`
  - `internal/routes`
  - `internal/bootstrap`
  - `internal/database`
- Introduced dependency injection with `fx` modules for clearer wiring and lifecycle management.

### 2. Unified CLI entrypoint

- Replaced split binaries with a single CLI (`cmd/main.go`) using Cobra commands:
  - `server`
  - `seed`
  - `migrate up|down|clean`
  - `version`

### 3. Configuration system

- Added YAML-based config loading (`config/config.yaml`) with env override support.
- Added validation (required database fields, valid ports).
- Added config tests to verify loading, overrides, defaults, and validation behavior.

### 4. Database and migrations

- Added database module with connection lifecycle hooks.
- Added Goose migrator wrapper and migration commands.
- Replaced old SQL files with timestamped PostgreSQL migrations for:
  - `categories`
  - `products`
  - `product_variants`
- Added seed flow to migrate + populate deterministic sample data.

### 5. API and domain behavior

- Added/updated endpoints:
  - `GET /health`
  - `GET /catalog`
  - `GET /catalog/:code`
  - `GET /categories`
  - `POST /categories`
- Added request parsing and validation for catalog filters:
  - `offset`, `limit`, `category`, `price_lt`
- Implemented service/resource mapping to keep handlers thin and response formatting consistent.
- Added domain error types for not found and validation errors.

### 6. Middleware and operational concerns

- Added middleware for:
  - request ID propagation
  - request logging
  - CORS
  - centralized HTTP error handling
- Added shared JSON response helpers.

### 7. Delivery and documentation

- Added Dockerfile and updated docker-compose to run both Postgres and app service.
- Updated Makefile targets (run, seed, migrate, docker workflows, fmt).
- Added OpenAPI spec (`swagger.yaml`) and updated README with usage/config/test guidance.

### 8. Testing

- Added/expanded tests for:
  - config
  - request parsing
  - handlers
  - services
  - database/migrator
  - repository integration flow
  - response helpers
- Current state: `go test ./...` passes.

## Why This Is a Better Approach

### Clear separation of concerns

Handlers, services, repositories, and models have distinct responsibilities. This makes behavior easier to reason about, test in isolation, and change safely.

### Better maintainability and scalability

Module-based wiring and layered boundaries make it straightforward to add endpoints/features without creating tightly coupled code paths.

### Safer operations

Explicit config validation, deterministic migrations, and structured startup/shutdown behavior reduce runtime surprises and deployment risk.

### Improved developer experience

A single CLI entrypoint and consistent Makefile/docker workflows simplify local setup and common tasks (run, migrate, seed, test).

### Stronger correctness guarantees

The broader automated test coverage lowers regression risk and provides confidence in behavior across request parsing, service logic, and persistence.

## Assessment Alignment

This work addresses the assignment requirements while improving engineering quality:

- Catalog endpoint behavior expanded with filtering/pagination.
- Response utilities implemented and used consistently.
- Unit tests added for handler logic and new behavior.
- Additional integration and infrastructure tests included for completeness.
