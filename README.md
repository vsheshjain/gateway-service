# gateway-service

`gateway-service` is the validation gateway for the assignment. It sits between edge routing (ALB/nginx) and backend services.

Current middleware order:
1. Authentication
2. Rate Limiting
3. Tier Access Control
4. Feature Gating
5. Route Resolution
6. Reverse Proxy

## Folder Structure

```text
cmd/
  api/            -> main service bootstrap
  seed-routes/    -> seed endpoint_routes table
  seed-auth/      -> seed api_keys table
  seed-rate-limits/ -> seed tier_rate_limits table
  seed-tier-access/ -> seed tiers + tier_endpoint_permissions tables
  seed-feature-gate/ -> seed config_variables + config_variable_rules tables
  mock-backends/  -> local mock upstream/profile server

external/
  http_upstream_client.go
  stub_upstream_client.go
  auth_context_client.go
  stub_auth_context_client.go
  ratelimit/
    redis_store.go

internal/
  controller/
    gateway_controller.go
    auth_controller.go
  server/
    routes.go
    middleware/auth.go
    middleware/rate_limit.go
    middleware/tier_access.go
    middleware/feature_gate.go
  domain/
    errors.go
    routes/models.go
    gateway/models.go
    auth/models.go
    auth/errors.go
    ratelimit/models.go
    ratelimit/errors.go
    featuregate/models.go
    featuregate/errors.go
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
    ratelimit/
      repository.go
      models.go
      seed.go
    tieraccess/
      repository.go
      models.go
      seed.go
    featuregate/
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
    ratelimit/
      usecase.go
      service.go
    tieraccess/
      usecase.go
      service.go
    featuregate/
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

Start dependencies in this order. **Redis must be running before the gateway** — startup pings Redis and exits if it is unreachable (rate limiting is required, not optional).

### 1) Start Postgres

```bash
make docker-db
```

### 2) Start Redis

```bash
make docker-redis
```

Confirm Redis is up (default `localhost:6379`) before continuing. `USE_STUB_EXTERNAL` only stubs upstream/auth HTTP clients; rate limiting always uses Redis.

### 3) Seed DB tables

```bash
make seed-routes
make seed-auth
make seed-rate-limits
make seed-tier-access
make seed-feature-gate
```

### 4) Start mock backends

In a separate terminal:

```bash
make run-mocks
```

### 5) Start gateway

In another terminal (with Postgres, Redis, and seeds already done):

```bash
make run
```

If you see `redis startup check failed`, start Redis with `make docker-redis` and retry.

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
- `RATE_LIMIT_CACHE_REFRESH_SEC` (default `60`)
- `TIER_POLICY_CACHE_REFRESH_SEC` (default `60`)
- `FEATURE_GATE_CACHE_REFRESH_SEC` (default `60`)
- `USE_STUB_EXTERNAL` (`true` uses local stubs for upstream + auth context)
- `REDIS_HOST` (default `localhost`)
- `REDIS_PORT` (default `6379`)
- `REDIS_PASSWORD` (default empty)
- `REDIS_DB` (default `0`)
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
- `make seed-rate-limits` -> seed tier rate limits
- `make seed-tier-access` -> seed tier endpoint permissions
- `make seed-feature-gate` -> seed config variables and rules
- `make docker-db` -> start Postgres only
- `make docker-redis` -> start Redis only
- `make docker-run` -> start all compose services
- `make docker-down` -> stop compose services
- `make test` -> run tests

## Rate Limit Validation

Requires the full local stack: Postgres, Redis, seeds, mock backends (`:8090`), and gateway (`:8080`).

With `USE_STUB_EXTERNAL=false`, auth context is loaded from the mock profile API (`GET /v1/user/profile/:profile_id`), which returns **tier `free`** (capacity **20**, refill **0.33/sec**). Bucket key format: `ratelimit:<profile_id>:<tier>` (e.g. `ratelimit:profile001:free`).

Seeded keys:

| API key | Profile ID |
|---------|------------|
| `sk_live_demo_key_1` | `profile001` |
| `sk_live_demo_key_2` | `profile002` |

### 1) Confirm profile API (mock)

```bash
curl -sS http://localhost:8090/v1/user/profile/profile001
```

Expected JSON includes `"tier": "free"` and `"status": "active"`.

### 2) Single proxied request (should pass)

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}'
```

### 3) Burst until rate limited (429)

Free tier allows **20** requests in a burst; send more than that quickly:

```bash
for i in $(seq 1 25); do
  code=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST http://localhost:8080/v1/translate \
    -H "Authorization: Bearer sk_live_demo_key_1" \
    -H "Content-Type: application/json" \
    -d '{"text":"hello"}')
  echo "req=$i status=$code"
  if [ "$code" = "429" ]; then
    echo "rate limited at request $i"
    break
  fi
done
```

On `429`, the gateway returns:

```json
{
  "error": "rate_limit_exceeded",
  "message": "Rate limit exceeded for current subscription tier."
}
```

### 4) Inspect 429 response body

Run after the bucket is exhausted (step 3):

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

### 5) Second profile (separate bucket)

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_2" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}'
```

Uses `profile002` → `ratelimit:profile002:free`, independent of `profile001`.

**Note:** With `USE_STUB_EXTERNAL=true`, the auth stub returns tier `pro` (not `free`); rate limiting still uses Redis. Use `USE_STUB_EXTERNAL=false` and mock backends to align rate limit + tier access tests on **free**.

## Tier Access Validation

Tier access runs after rate limiting. Confirm profile tier from mock:

```bash
curl -sS http://localhost:8090/v1/user/profile/profile001
```

With `USE_STUB_EXTERNAL=false`, mock profile API returns `"tier": "free"`. Seeded **free** permissions allow `POST /v1/translate` and `POST /v1/transliterate` only.

Use `sk_live_demo_key_1` (`profile001`) unless noted otherwise.

### Free tier — allowed (pass)

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `200` after auth, rate limit, and tier access (then upstream mock).

### Free tier — denied (403)

Pro-only endpoint; not in free tier policy:

```bash
curl -sS -X POST http://localhost:8080/v1/speech-to-text \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `403` with:

```json
{
  "error": "tier_access_denied",
  "message": "Current subscription tier does not allow access to this endpoint."
}
```

### Other tiers (optional)

With mock returning `"tier": "pro"`, `POST /v1/translate` is allowed; `POST /v1/agents/create` is denied (enterprise-only). With `USE_STUB_EXTERNAL=true`, the auth stub returns tier `pro` (not `free`) — use HTTP profile client or change the stub to test free tier behavior.

## Feature Gating Validation

Feature gating runs **after** tier access. Gated routes today:

| Method | Route | Config variable | Deny when value |
|--------|-------|-----------------|-----------------|
| `POST` | `/v1/speech-to-text`, `/v1/text-to-speech`, `/v1/speech-to-text-translate` | `speech_to_text_enabled` | `0` |
| `POST` | `/v1/agents/create` | `block_inference_for_users` | `1` |
| `GET` | `/v1/agents/{id}/analytics` | `block_inference_for_users` | `1` |

Requires seeds through `make seed-feature-gate`, mock backends, and gateway running. Profile API (`USE_STUB_EXTERNAL=false`) returns cohorts used by rules:

| Profile ID | API key | Cohorts (mock) |
|------------|---------|----------------|
| `profile001` | `sk_live_demo_key_1` | `under_18` |
| `profile002` | `sk_live_demo_key_2` | `speech_disabled` |

Seeded rules (priority DESC, first match wins):

- `block_inference_for_users`: default `0`; priority `200` `profile001` → `0` (VIP override); priority `100` cohort `under_18` → `1`.
- `speech_to_text_enabled`: default `1`; cohort `speech_disabled` → `0`.

**Note:** Default mock tier is `free`. Pro/enterprise-only gated endpoints return `tier_access_denied` before feature gate. To hit `feature_gate_denied` via curl, temporarily set the mock profile `tier` to one that allows the endpoint (e.g. `pro` for speech routes on `profile002` in `cmd/mock-backends/main.go`). Rule precedence is covered in `internal/usecase/featuregate/service_test.go`.

### No gate on route (pass)

`POST /v1/translate` is not bound to a config variable:

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `200` (after auth, rate limit, tier access; feature gate is a no-op).

### Speech disabled cohort (403 feature gate)

After setting mock `profile002` tier to `pro` (so tier access allows speech):

```bash
curl -sS http://localhost:8090/v1/user/profile/profile002
```

```bash
curl -sS -X POST http://localhost:8080/v1/speech-to-text \
  -H "Authorization: Bearer sk_live_demo_key_2" \
  -H "Content-Type: application/json" \
  -d '{}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `403`:

```json
{
  "error": "feature_gate_denied",
  "message": "Access to this feature is currently restricted for your account."
}
```

### Under-18 inference block (403 feature gate)

After setting mock `profile002` tier to `enterprise` and adding cohort `under_18` (or using a profile with that cohort and enterprise tier), `POST /v1/agents/create` evaluates `block_inference_for_users` to `1`:

```bash
curl -sS -X POST http://localhost:8080/v1/agents/create \
  -H "Authorization: Bearer sk_live_demo_key_2" \
  -H "Content-Type: application/json" \
  -d '{}' \
  -w "\nhttp_code=%{http_code}\n"
```

### VIP profile override (pass)

With mock `profile001` tier `enterprise`, `POST /v1/agents/create` with `sk_live_demo_key_1` is allowed despite `under_18` (priority 200 profile rule sets value `0`):

```bash
curl -sS -X POST http://localhost:8080/v1/agents/create \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `200` when tier access and feature gate both allow the request.
