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

Each layer uses a small index file for interfaces and one folder per table/feature.

```text
cmd/
  api/                  -> gateway bootstrap and dependency wiring
  seed-routes/          -> DB seed script for endpoint_routes
  mock-backends/        -> mock upstream server

external/               -> outbound adapters (HTTP/stub)

internal/
  controller/           -> HTTP handlers
  server/               -> Fiber app + middleware + route registration

  domain/
    errors.go           -> shared domain errors
    routes/models.go    -> route DTOs (EndpointRoute, CacheStatus)
    gateway/models.go   -> gateway request/response DTOs

  repository/
    repository.go       -> parent Repository struct + interfaces + New()
    routes/
      repository.go     -> interface + GORM implementation
      models.go         -> GORM model + ToDomain conversion
      seed.go           -> default seed rows

  usecase/
    usecase.go          -> parent Usecase struct + interfaces + New()
    gateway/
      usecase.go        -> gateway.Usecase + UpstreamClient interfaces
      service.go        -> business logic implementation
      helper.go         -> route normalization/matching helpers

  config/               -> env config loader
  database/             -> DB init + automigrate helper
```

## Layer Responsibilities

- `controller` only handles HTTP concerns.
- `usecase/gateway` owns business flow and route cache lifecycle.
- `repository/routes` owns route persistence and DB access.
- `external` owns all outbound network calls to upstream services.
- `domain/*` keeps DTOs per feature area; `domain/errors.go` keeps shared errors.

Dependency direction:

`server -> controller -> usecase -> (repository + external)`, with `domain` shared.

When adding a new table later:
1. Add interface alias + field on parent `Repository` struct in `repository/repository.go`.
2. Wire sub-repo in `repository.New()`.
3. Create `repository/<table>/` with `repository.go`, `models.go`.
4. Mirror in `domain/<table>/` and `usecase/<feature>/`, then wire in parent `usecase.New()`.

Pass `*repository.Repository` / `*usecase.Usecase` across layers for cross-feature access.

## Request Lifecycle (Current Phase)

1. Request enters Fiber route in `controller`.
2. `usecase` normalizes incoming path (including dynamic routes).
3. `usecase` resolves route from in-memory cache loaded at startup.
4. `external` adapter forwards request to upstream service.
5. Upstream response is returned to client with status/body passthrough.

No route mapping means `404`, invalid method on known route means `405`, upstream failures map to `502`.

## Run Locally

Gateway reads route mappings from Postgres at startup, so start the database first.

### 1) Start Postgres

```bash
make docker-db
```

This starts only the `psql_bp` container on port `5432` (from `.env`).

### 2) Seed route mappings

```bash
make seed-routes
```

Run once after DB is up (or again when defaults change). This auto-migrates `endpoint_routes` and upserts assignment routes.

### 3) Start mock backends (separate terminal)

```bash
make run-mocks
```

Serves assignment endpoints on `http://localhost:8090`.

### 4) Start gateway service

```bash
make run
```

Gateway listens on `http://localhost:8080`.

When gateway starts, it loads the latest routes from DB into the in-memory cache.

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
- `make docker-db` -> start Postgres only (detached)
- `make docker-run` -> start all docker compose services
- `make docker-down` -> stop docker compose services
- `make watch` -> live reload mode with `air`
- `make test` -> run tests
- `make clean` -> clean generated binaries
