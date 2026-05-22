# gateway-service

`gateway-service` is the validation gateway for the assignment. It sits between edge routing (ALB/nginx) and backend services.

Current middleware order:
1. Authentication
2. Rate Limiting (next phase)
3. Tier Access Control (next phase)
4. Feature Gating (next phase)
5. Route Resolution
6. Reverse Proxy

## Folder Structure

```text
cmd/
  api/            -> main service bootstrap
  seed-routes/    -> seed endpoint_routes table
  seed-auth/      -> seed api_keys table
  mock-backends/  -> local mock upstream/profile server

external/
  http_upstream_client.go
  stub_upstream_client.go
  auth_context_client.go
  stub_auth_context_client.go

internal/
  controller/
    gateway_controller.go
    auth_controller.go
  server/
    routes.go
    middleware/auth.go
  domain/
    errors.go
    routes/models.go
    gateway/models.go
    auth/models.go
    auth/errors.go
  repository/
    repository.go
    routes/
      repository.go
      models.go
      seed.go
    auth/
      repository.go
      models.go
      seed.go
  usecase/
    usecase.go
    gateway/
      usecase.go
      service.go
      helper.go
    auth/
      usecase.go
      service.go
  config/
  database/
```

## Layer Rules

- `server -> controller -> usecase -> (repository + external)`.
- Controllers do HTTP only.
- Usecases do business logic and orchestration.
- Repository handles GORM persistence.
- External handles outbound HTTP clients.

Parent containers:
- `internal/repository/repository.go` holds all sub-repositories.
- `internal/usecase/usecase.go` holds all sub-usecases.

## Runtime Flow

- `/v1/*` requests pass auth middleware first.
- Valid key -> auth context is loaded and attached to request locals.
- Request continues to existing route resolution + proxy flow.

Error behavior:
- Missing/invalid/expired/revoked key -> `401`.
- Unknown route -> `404`.
- Invalid method -> `405`.
- Upstream failure -> `502`.

## Run Locally

### 1) Start Postgres

```bash
make docker-db
```

### 2) Seed DB tables

```bash
make seed-routes
make seed-auth
```

### 3) Start mock backends

```bash
make run-mocks
```

### 4) Start gateway

```bash
make run
```

## Admin/Auth Endpoints

- `POST /admin/v1/auth/keys` -> create key
- `GET /admin/v1/auth/keys?limit=50` -> list keys
- `POST /admin/v1/auth/keys/:id/revoke` -> revoke key

Sample key from auth seed:
- `sk_live_demo_key_1`
- `sk_live_demo_key_2`

Use in request:

```bash
curl -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1"
```

## Environment Variables

- `PORT` (default `8080`)
- `UPSTREAM_TIMEOUT_MS` (default `5000`)
- `AUTH_CONTEXT_TIMEOUT_MS` (default `50`)
- `USE_STUB_EXTERNAL` (`true` uses local stubs for upstream + auth context)
- `TRANSLATE_SERVICE_URL`
- `TRANSLITERATE_SERVICE_URL`
- `SPEECH_SERVICE_URL`
- `AGENTS_SERVICE_URL`
- `PROFILE_SERVICE_URL`
- `MOCK_BACKENDS_PORT` (default `8090`)

## Make Targets

- `make run` -> run gateway
- `make run-mocks` -> run mock backends
- `make seed-routes` -> seed route mappings
- `make seed-auth` -> seed API keys
- `make docker-db` -> start Postgres only
- `make docker-run` -> start all compose services
- `make docker-down` -> stop compose services
- `make test` -> run tests
