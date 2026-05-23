# gateway-service

Validation API gateway that sits between edge routing (ALB/nginx) and backend microservices.

**Middleware order (every `/v1/*` request):**

```text
Authentication → Rate limiting → Tier access → Feature gating → Route resolution → Reverse proxy
```

## Folder structure

```text
cmd/
  api/                 main gateway
  seed-*/              Postgres seed binaries
  mock-backends/       local upstream + profile API (:8090)
external/              HTTP upstream, profile client, Redis rate-limit store
internal/
  observability/sentry/  Managed Sentry SDK init and spans
  server/middleware/   auth, rate_limit, tier_access, feature_gate
  controller/          gateway + admin auth HTTP
  usecase/             business logic per bounded context
  repository/          GORM persistence + seed data
  domain/              shared types and errors
```

## Layer rules

- `server → controller → usecase → (repository + external)`
- Controllers: HTTP only. Usecases: business logic. Repository: Postgres. External: outbound HTTP/Redis.

## Run locally

Use **three terminals** (or background processes): Postgres + Redis, mock backends, gateway.

### Environment (`.env`)

`make docker-db`, seed commands, and `make run` all read from a `.env` file in `gateway-service/` (see `.env.example`; `.env` is gitignored).

1. Create `.env` from the example template:

```bash
cd gateway-service
cp .env.example .env
```

2. If you already have a `.env` with other settings, copy the **Postgres** variables from `.env.example` into your main `.env` so Docker Compose and the gateway use the same credentials:

```bash
BLUEPRINT_DB_HOST=localhost
BLUEPRINT_DB_PORT=5432
BLUEPRINT_DB_DATABASE=blueprint
BLUEPRINT_DB_USERNAME=melkey
BLUEPRINT_DB_PASSWORD=password1234
BLUEPRINT_DB_SCHEMA=public
```

Also copy the `REDIS_*` block from `.env.example` if it is missing — rate limiting requires Redis at startup.

Adjust other values in `.env` as needed (upstream URLs, `PROFILE_SERVICE_URL`, optional `SENTRY_DSN`, etc.).

### 1) Postgres

```bash
make docker-db
```

### 2) Redis

Rate limiting requires Redis at startup (gateway pings Redis and exits if unreachable).

```bash
make docker-redis
```

### 3) Sentry — observability (optional)

Uses [sentry-go](https://docs.sentry.io/platforms/go/) against **managed Sentry** (e.g. [sentry.io](https://sentry.io) trial). No extra Docker services. Skip if you do not need traces; the gateway starts without `SENTRY_DSN`.

1. Create a Sentry account and **project** (platform: Go).
2. Copy the **DSN** from **Settings → Client Keys (DSN)** (format like `https://<key>@o<org>.ingest.sentry.io/<project>`).
3. Add to `.env` (see `.env.example`):

```bash
SENTRY_DSN=https://your-key@o123456.ingest.sentry.io/123456
SENTRY_ENVIRONMENT=local
SENTRY_TRACES_SAMPLE_RATE=1.0
```

4. Start the gateway (`make run`). Each `/v1/*` request emits a transaction with child spans: `middleware.auth`, `middleware.rate_limit`, `middleware.tier_access`, `middleware.feature_gate`, `gateway.route_resolution`, `gateway.proxy`, and outbound `http.client` calls.

View traces under **Performance** and latency distributions under **Metrics** in the Sentry UI. Emitted metrics include:

| Metric | Description |
|--------|-------------|
| `gateway.http.request.latency` | End-to-end latency per route (all endpoints) |
| `gateway.middleware.latency` | Per-stage latency (`auth`, `rate_limit`, `tier_access`, `feature_gate`) |
| `gateway.route_resolution.latency` | Postgres route lookup + match |
| `gateway.proxy.latency` | Upstream HTTP forward |
| `gateway.http.client.latency` | Outbound profile/upstream HTTP calls |

`Authorization` headers are stripped before events are sent.

### 4) Seed all tables

```bash
make seed-all
```

Equivalent to: `seed-routes`, `seed-auth`, `seed-rate-limits`, `seed-tier-access`, `seed-feature-gate`.

### 5) Mock backends (`:8090`)

```bash
make run-mocks
```

Implements every upstream route from `seed-routes` plus `GET /v1/user/profile/:profile_id` for auth context.

Optional: list test personas the mock exposes:

```bash
curl -sS http://localhost:8090/_mock/personas | jq
```

### 6) Gateway (`:8080`)

With mock backends running, start the gateway (it calls the mock for profile context and upstream proxying):

```bash
make run
```

Defaults: `PROFILE_SERVICE_URL=http://localhost:8090`, upstream service URLs from env / seed point at `:8090`.

---

## Seeded test data (quick reference)

### API keys (`make seed-auth`)

| API key | Profile | Mock tier | Cohorts | Use for |
|---------|---------|-----------|---------|---------|
| `sk_live_demo_key_1` | `profile001` | `free` | `under_18` | Rate limit (20 burst), tier allow translate, tier deny speech |
| `sk_live_demo_key_2` | `profile002` | `pro` | `speech_disabled` | Tier allow speech, feature gate deny speech |
| `sk_live_demo_key_3` | `profile003` | `enterprise` | `under_18` | Tier allow agents, feature gate deny agents |

Re-seed after changing `internal/repository/auth/seed.go` (e.g. new key 3): `make seed-auth`.

### Rate limits (`make seed-rate-limits`)

| Tier | Bucket | Refill/sec |
|------|--------|------------|
| `free` | 20 | 0.33 |
| `pro` | 200 | 3 |
| `enterprise` | 2000 | 30 |

Redis key: `ratelimit:<profile_id>:<tier>` (e.g. `ratelimit:profile001:free`).

### Tier permissions (`make seed-tier-access`)

| Tier | Allowed endpoints (summary) |
|------|----------------------------|
| `free` | `POST /v1/translate`, `POST /v1/transliterate` |
| `pro` | free + speech, TTS, `POST /v1/translate/batch` |
| `enterprise` | pro + `POST /v1/speech-to-text-translate`, `POST /v1/agents/create`, `GET /v1/agents/{id}/analytics` |

### Feature gate config (`make seed-feature-gate`)

| Config key | Default | Rules (first match wins, higher priority first) |
|------------|---------|--------------------------------------------------|
| `block_inference_for_users` | `0` | p200: `profile001` → `0` (VIP allow); p100: cohort `under_18` → `1` (deny) |
| `speech_to_text_enabled` | `1` | p100: cohort `speech_disabled` → `0` (deny) |

Gated routes: speech/TTS/STT-translate → `speech_to_text_enabled` (deny if `0`); `POST /v1/agents/create`, `GET /v1/agents/{id}/analytics` → `block_inference_for_users` (deny if `1`).

### Routes (`make seed-routes`)

All public routes proxy to `http://localhost:8090` by default (see `internal/repository/routes/seed.go`).

---

## Manual testing guide

Convention for curls:

- Gateway: `http://localhost:8080`
- Add `-w "\nhttp_code=%{http_code}\n"` to see status codes
- Use `-i` to see response headers
- JSON bodies use `Content-Type: application/json`

### 0) Sanity checks

**Gateway health** (no auth):

```bash
curl -sS http://localhost:8080/health | jq
```

**Mock backends health:**

```bash
curl -sS http://localhost:8090/health | jq
```

**Profile API** (what auth middleware will load for key 1):

```bash
curl -sS http://localhost:8090/v1/user/profile/profile001 | jq
```

Expect `"tier": "free"` and `"cohorts": ["under_18"]`.

---

### 1) Authentication

Auth runs first. Invalid or missing keys never reach rate limit or proxy.

**Missing `Authorization` → `401`**

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

```json
{"error":"unauthorized","message":"Invalid or expired API key."}
```

**Invalid key → `401`**

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_invalid" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

**Valid key → continues** (see proxy section below).

---

### 2) Rate limiting

Uses Redis token bucket per `profile_id` + tier from profile API. Only runs after successful auth.

**Single allowed request** (`profile001` / `free`):

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `http_code=200` and upstream JSON with `"service":"translate-service"`.

**Burst until `429`** (free tier capacity **20**):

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

```json
{"error":"rate_limit_exceeded","message":"Rate limit exceeded for current subscription tier."}
```

**Separate bucket for another profile** (should still work after profile001 is exhausted):

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_2" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

**Reset a bucket** (optional, for re-running burst tests):

```bash
redis-cli DEL ratelimit:profile001:free
```

---

### 3) Tier access control

Runs after rate limit. Compares auth context **tier** to `tier_endpoint_permissions` in Postgres.

**Allowed** — `profile001` (`free`) → `POST /v1/translate`:

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `200`.

**Denied** — `profile001` (`free`) → `POST /v1/speech-to-text` (pro/enterprise only):

```bash
curl -sS -X POST http://localhost:8080/v1/speech-to-text \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `403` (tier access runs **before** feature gate, so you will not see `feature_gate_denied` here):

```json
{
  "error": "tier_access_denied",
  "message": "Current subscription tier does not allow access to this endpoint."
}
```

**Allowed on pro** — `profile002` → speech route passes tier check (feature gate may still deny):

```bash
curl -sS -X POST http://localhost:8080/v1/speech-to-text \
  -H "Authorization: Bearer sk_live_demo_key_2" \
  -H "Content-Type: application/json" \
  -d '{}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `403` with `feature_gate_denied` (not tier), because tier allows pro speech but cohort `speech_disabled` sets `speech_to_text_enabled=0`.

---

### 4) Feature gating

Runs after tier access. Only routes listed in `hardcodedRouteGates()` in `internal/usecase/featuregate/service.go` are evaluated; others pass through.

**No gate** — `POST /v1/translate` (not bound to a config variable):

```bash
curl -sS -X POST http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"hello"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `200`; feature gate is a no-op.

**Speech disabled cohort** — `profile002` (`pro` + `speech_disabled`):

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

**Under-18 inference block** — `profile003` (`enterprise` + `under_18`) on agents create:

```bash
curl -sS -X POST http://localhost:8080/v1/agents/create \
  -H "Authorization: Bearer sk_live_demo_key_3" \
  -H "Content-Type: application/json" \
  -d '{"name":"demo-agent"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `403` `feature_gate_denied` (`block_inference_for_users` evaluates to `1`).

**VIP profile override** — `profile001` with priority-200 rule forcing `block_inference_for_users=0`:

Tier must be `enterprise` (tier access allows `POST /v1/agents/create`). Default mock tier for `profile001` is `free`, so restart mocks with:

```bash
MOCK_PROFILE001_TIER=enterprise make run-mocks
```

Then:

```bash
curl -sS -X POST http://localhost:8080/v1/agents/create \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"name":"vip-agent"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `200` and `"service":"agents-service"`. `profile001` still has cohort `under_18`, but the VIP rule wins over the cohort deny rule.

Unset override by restarting mocks without `MOCK_PROFILE001_TIER`.

---

### 5) Route resolution and reverse proxy

Handled in `gateway_controller` after all middleware succeeds.

**Happy path** — proxied upstream body:

```bash
curl -sS -X POST http://localhost:8080/v1/transliterate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -H "Content-Type: application/json" \
  -d '{"text":"namaste"}' \
  -w "\nhttp_code=%{http_code}\n"
```

Expect JSON like:

```json
{"service":"transliterate-service","endpoint":"/v1/transliterate","status":"ok"}
```

**Dynamic path** — `GET /v1/agents/{id}/analytics` (`profile003` / enterprise):

```bash
curl -sS "http://localhost:8080/v1/agents/agent-42/analytics" \
  -H "Authorization: Bearer sk_live_demo_key_3" \
  -w "\nhttp_code=%{http_code}\n"
```

Expect `"id":"agent-42"` in the response from the mock.

**Unknown route → `404`**

```bash
curl -sS http://localhost:8080/v1/does-not-exist \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -w "\nhttp_code=%{http_code}\n"
```

```json
{"error":"route_not_found","message":"No route mapping found for this endpoint."}
```

**Wrong HTTP method → `405`** (route exists for `POST` only):

```bash
curl -sS -X GET http://localhost:8080/v1/translate \
  -H "Authorization: Bearer sk_live_demo_key_1" \
  -w "\nhttp_code=%{http_code}\n"
```

```json
{"error":"method_not_allowed","message":"HTTP method is not allowed for this endpoint."}
```

**Upstream failure → `502`** — stop mock backends or point `TRANSLATE_SERVICE_URL` at a dead host, then repeat a valid curl; expect `upstream_failure`.

---

### 6) End-to-end checklist

Run in order to see each layer reject or pass as expected:

| Step | Curl intent | Key | Expected |
|------|-------------|-----|----------|
| 1 | No auth header | — | `401` |
| 2 | Valid translate | `sk_live_demo_key_1` | `200` proxy JSON |
| 3 | Free tier deny speech | key 1 | `403` tier_access_denied |
| 4 | Pro speech + speech_disabled | key 2 | `403` feature_gate_denied |
| 5 | Enterprise agents + under_18 | key 3 | `403` feature_gate_denied |
| 6 | VIP agents (mock tier override) | key 1 + `MOCK_PROFILE001_TIER=enterprise` | `200` |
| 7 | Unknown path | key 1 | `404` |
| 8 | GET on POST-only route | key 1 | `405` |
| 9 | Rate limit burst | key 1 (loop) | `429` |

---

## Admin auth endpoints

No API key required (admin surface):

- `POST /admin/v1/auth/keys` — create key
- `GET /admin/v1/auth/keys?limit=50` — list keys
- `POST /admin/v1/auth/keys/:id/revoke` — revoke key

## Environment variables

| Variable | Default | Notes |
|----------|---------|--------|
| `PORT` | `8080` | Gateway listen port |
| `UPSTREAM_TIMEOUT_MS` | `5000` | Upstream HTTP timeout |
| `AUTH_CONTEXT_TIMEOUT_MS` | `50` | Profile service timeout |
| `PROFILE_SERVICE_URL` | `http://localhost:8090` | Profile / auth context API (mock backends) |
| `REDIS_HOST` / `REDIS_PORT` / `REDIS_PASSWORD` / `REDIS_DB` | localhost / 6379 / empty / 0 | Rate limit buckets |
| `TRANSLATE_SERVICE_URL`, `TRANSLITERATE_SERVICE_URL`, `SPEECH_SERVICE_URL`, `AGENTS_SERVICE_URL` | `http://localhost:8090` | Upstream bases for seed-routes |
| `MOCK_BACKENDS_PORT` | `8090` | Mock server port |
| `MOCK_PROFILE001_TIER` | (empty) | Override tier for `profile001` in mock (e.g. `enterprise` for VIP test) |
| `BLUEPRINT_DB_*` | see `internal/config/config.go` | Postgres connection |
| `SENTRY_DSN` | (empty) | Managed Sentry ingest URL; empty disables tracing |
| `SENTRY_ENVIRONMENT` | `local` | Environment tag in Sentry |
| `SENTRY_TRACES_SAMPLE_RATE` | `1.0` | Trace sampling (`1.0` = 100% for assignment) |
| `SENTRY_DEBUG` | `false` | Sentry SDK debug logging |

## Make targets

| Target | Description |
|--------|-------------|
| `make run` | Start gateway |
| `make run-mocks` | Start mock backends |
| `make seed-all` | Run all seed commands |
| `make seed-routes` / `seed-auth` / `seed-rate-limits` / `seed-tier-access` / `seed-feature-gate` | Individual seeds |
| `make docker-db` / `make docker-redis` | Start Postgres / Redis |
| `make test` | Unit tests |

## Production note (interview)

This repo loads route, tier, and feature-gate configuration from **Postgres on each request** to keep the assignment simple. In production you would typically add in-memory snapshots, Redis cache-aside, or `atomic.Value` refresh—and keep Redis only for rate-limit bucket state.
