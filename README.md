# gateway-service

`gateway-service` is an API validation gateway foundation for the assignment flow.

It sits between an external gateway (ALB/nginx) and backend services, and is built to support this middleware chain incrementally:

1. Authentication
2. Rate Limiting
3. Tier Access Control
4. Feature Gating
5. Route Resolution
6. Reverse Proxy

Phase 1 currently focuses on route resolution and proxy foundations with a clean layered architecture.
Route mappings now use PostgreSQL as the source of truth and are loaded into memory at startup.

## Folder Structure (First-Time Reader Guide)

```text
cmd/
  api/                -> main gateway bootstrap and dependency wiring
  mock-backends/      -> lightweight mock upstream server for assignment endpoints

external/             -> outbound service adapters/stubs used by usecases

internal/
  controller/         -> Fiber HTTP handlers, request parsing, response mapping
  usecase/            -> business logic (normalize route, resolve mapping, invoke external)
  repository/         -> persistence-facing models and route repository implementations
  domain/             -> core DTOs/contracts/errors shared across layers
  server/             -> Fiber app setup, middleware registration, top-level routing
  config/             -> env-driven application configuration loader
  database/           -> existing DB utility package (not on phase-1 hot path)
```

## Layer Responsibilities

- `controller` only handles HTTP concerns.
- `usecase` owns business flow and route cache lifecycle.
- `repository` owns route persistence shape and loading.
- `external` owns all outbound network calls to upstream services.
- `domain` keeps shared request-response and route contracts.

Dependency direction is intentionally one-way:

`server -> controller -> usecase -> (repository + external)`, with `domain` shared.

## Request Lifecycle (Current Phase)

1. Request enters Fiber route in `controller`.
2. `usecase` normalizes incoming path (including dynamic routes).
3. `usecase` resolves route from in-memory cache loaded at startup.
4. `external` adapter forwards request to upstream service.
5. Upstream response is returned to client with status/body passthrough.

No route mapping means `404`, invalid method on known route means `405`, upstream failures map to `502`.

## Run Locally

### 1) Start mock backends

```bash
make run-mocks
```

This serves all assignment endpoints on `http://localhost:8090`.

### 2) Run gateway service

```bash
make run
```

Gateway defaults to `http://localhost:8080`.

### Seed route mappings in DB

Run this once after DB is up (or anytime route defaults need to be upserted):

```bash
make seed-routes
```

The seed command:
- runs GORM auto-migration for `endpoint_routes`
- upserts assignment route mappings into DB
- keeps DB as the single source of truth

When gateway starts, it reads latest mappings from DB and builds the in-memory cache.

## Environment Variables

Core variables used by phase 1:

- `PORT` (gateway port, default `8080`)
- `UPSTREAM_TIMEOUT_MS` (default `5000`)
- `USE_STUB_EXTERNAL` (`true` uses in-process external stub, `false` uses real HTTP client)
- `TRANSLATE_SERVICE_URL`
- `TRANSLITERATE_SERVICE_URL`
- `SPEECH_SERVICE_URL`
- `AGENTS_SERVICE_URL`
- `MOCK_BACKENDS_PORT` (default `8090`)

By default, all service URLs point to the local mock backend server on `:8090`.

## Manual Verification (Smoke)

With gateway running on `:8080`:

```bash
curl -X POST http://localhost:8080/v1/translate
curl -X POST http://localhost:8080/v1/transliterate
curl -X POST http://localhost:8080/v1/speech-to-text
curl -X POST http://localhost:8080/v1/text-to-speech
curl -X POST http://localhost:8080/v1/translate/batch
curl -X POST http://localhost:8080/v1/speech-to-text-translate
curl -X POST http://localhost:8080/v1/agents/create
curl http://localhost:8080/v1/agents/agent_123/analytics
curl http://localhost:8080/health
```

## Make Targets

- `make build` -> build gateway binary
- `make build-mocks` -> build mock backend binary
- `make run` -> run gateway
- `make run-mocks` -> run mock backends
- `make seed-routes` -> auto-migrate and upsert route mappings
- `make docker-run` -> start docker compose services
- `make docker-down` -> stop docker compose services
- `make watch` -> live reload mode with `air`
- `make test` -> run tests
- `make clean` -> clean generated binaries
