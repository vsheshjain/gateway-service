# API Validation Gateway — Design Document

Standalone architecture and implementation reference for `gateway-service/`.

---

## 1. Overview

The **Validation API Gateway** is the public API surface for Sarvam-style AI endpoints. Clients never call backend microservices directly. Traffic flows **Client → ALB/nginx → Validation Gateway → backend services**. The gateway owns the `/v1/*` contract: it authenticates API keys, enforces per-profile rate limits and subscription-tier endpoint rules, evaluates feature/configuration gates, resolves routes from Postgres, and reverse-proxies to upstream HTTP services. nginx/ALB forwards requests without performing auth or policy checks. Only requests that pass all validation stages reach route resolution and the proxy layer.

---

## 2. Tech Stack & Justification

| Choice | Role | Why |
|--------|------|-----|
| **Go 1.26** | Language | Low overhead and strong concurrency fit an I/O-bound gateway (many concurrent proxy + Redis/Postgres calls). |
| **Fiber v2** | HTTP framework | Fast HTTP router/middleware model; middleware chain maps cleanly to Auth → Rate Limit → Tier → Feature Gate → Proxy. |
| **GORM + PostgreSQL** | Persistence | Source of truth for API keys, routes, tier policies, rate-limit tier config, and configuration variables. |
| **go-redis + Lua** | Rate-limit state | Atomic token-bucket updates across horizontally scaled gateway instances. |
| **net/http (external)** | Upstream + profile client | Simple outbound HTTP for reverse proxy and internal profile/auth-context fetch. |
| **sentry-go** | Observability | Managed Sentry ingest; transactions and spans when `SENTRY_DSN` is set. |

Configuration is loaded via `internal/config` and `.env` (godotenv autoload in `cmd/api/main.go`).

---

## 3. Architecture

### 3.1 System context

```mermaid
flowchart LR
    Client([Client])
    Edge[ALB / nginx]
    GW[Validation Gateway<br/>:8080]
    PG[(PostgreSQL)]
    RD[(Redis)]
    Profile[Profile service<br/>mock :8090]
    Upstream[Backend services<br/>mock :8090]

    Client --> Edge --> GW
    GW --> PG
    GW --> RD
    GW --> Profile
    GW --> Upstream
```

### 3.2 Middleware pipeline

```mermaid
flowchart TB
    subgraph Gateway["Validation Gateway"]
        direction TB
        A[① Authentication]
        B[② Rate limiting]
        C[③ Tier access]
        D[④ Feature gating]
        E[⑤ Route resolution]
        F[⑥ Reverse proxy]
        A --> B --> C --> D --> E --> F
    end

    IN[Incoming /v1 request] --> A
    F --> OUT[Client response]

    A -.->|api_keys + profile HTTP| PG1[(Postgres + Profile API)]
    B -.->|tier_rate_limits| PG2[(Postgres)]
    B -.->|bucket state| RD[(Redis)]
    C -.->|tier_endpoint_permissions| PG3[(Postgres)]
    D -.->|config_variables + rules| PG4[(Postgres)]
    E -.->|endpoint_routes| PG5[(Postgres)]
    F -.->|HTTP forward| UP[Upstream]
```

**Proxy step:** After middleware succeeds, `GatewayController.ProxyHandler` builds a `domain/gateway.Request` and calls `uc.Gateway.HandleProxy`. The usecase normalizes the path (including `{id}` templates), loads `endpoint_routes` from Postgres, matches method + path, builds the upstream URL (path params + query), and forwards via `external.HTTPUpstreamClient`. The controller copies upstream status, headers, and body to the client (skipping hop-by-hop headers). Successful responses are not transformed.

### 3.3 Observability (managed Sentry + sentry-go)

When `SENTRY_DSN` is set, the gateway exports **transactions** (one per HTTP request) and **child spans** to **managed Sentry** (e.g. sentry.io). No observability containers in `docker-compose`. Default **traces sample rate = 1.0** (100%). Without a DSN, `internal/observability/sentry` no-ops and the gateway behaves as before.

```mermaid
flowchart TB
    T[transaction per HTTP request]
    T --> A[middleware.auth]
    T --> B[middleware.rate_limit]
    T --> C[middleware.tier_access]
    T --> D[middleware.feature_gate]
    T --> E[gateway.route_resolution]
    T --> F[gateway.proxy]
    A --> H[http.client profile]
    F --> G[http.client upstream]
```

- **Fiber:** `sentryfiber` middleware creates the root transaction (`Repanic: true`).
- **Middleware / usecase:** `observability.StartSpan` for each validation stage and proxy steps.
- **Outbound HTTP:** instrumented `http.Transport` wraps profile and upstream clients.
- **Privacy:** `BeforeSend` removes `Authorization` / cookies from exported events.
- **Errors:** only unexpected failures (e.g. `502`, middleware `500`) are captured; expected `401` / `403` / `429` set span status only.
- **Metrics:** `sentry.NewMeter` distribution metrics (milliseconds) for request, middleware, route resolution, proxy, and outbound HTTP latency (`DisableMetrics: false`).

### 3.4 End-to-end request flow

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant G as Gateway
    participant PG as PostgreSQL
    participant R as Redis
    participant P as Profile service
    participant U as Upstream

    C->>G: HTTP /v1/* + Authorization Bearer

    rect rgb(240, 248, 255)
        Note over G,P: ① Authentication
        G->>G: SHA-256 hash API key
        G->>PG: SELECT api_keys BY key_hash
        alt invalid / revoked / expired
            G-->>C: 401 unauthorized
        end
        G->>P: GET /v1/user/profile/{profile_id}
        alt profile unavailable
            G-->>C: 401 unauthorized
        end
        G->>G: Store AuthContext in Locals
    end

    rect rgb(255, 248, 240)
        Note over G,R: ② Rate limiting
        G->>PG: SELECT tier_rate_limits BY tier
        G->>R: Lua script ConsumeToken
        alt tokens exhausted
            G-->>C: 429 rate_limit_exceeded
        end
        Note over G,R: Redis error → fail-open allow
    end

    rect rgb(240, 255, 240)
        Note over G,PG: ③ Tier access
        G->>G: Normalize path e.g. /v1/agents/{id}/analytics
        G->>PG: LIST tier_endpoint_permissions
        alt tier not permitted
            G-->>C: 403 tier_access_denied
        end
    end

    rect rgb(255, 240, 255)
        Note over G,PG: ④ Feature gating
        alt route has bound config key
            G->>PG: LIST config_variables + rules
            G->>G: Evaluate CV rules → integer value
            alt deny condition met
                G-->>C: 403 feature_gate_denied
            end
        end
    end

    rect rgb(248, 248, 248)
        Note over G,U: ⑤⑥ Route + proxy
        G->>PG: LIST endpoint_routes
        alt no match
            G-->>C: 404 / 405
        end
        G->>U: Forward method body headers query
        U-->>G: Upstream response
        G-->>C: Proxied status + body
    end
```

---

## 4. Core Components

### 4.1 Auth

API keys are owned and stored by the gateway in Postgres (`api_keys`): SHA-256 hash of the raw key (never plaintext), `key_prefix`, `profile_id`, `status` (`active` / `revoked` / `expired`), optional `expires_at`. Clients send `Authorization: Bearer <api_key>`. The auth middleware hashes the token, looks up the row in Postgres, validates status and expiry, then fetches authorization context from the profile service. The resulting `AuthContext` is stored in Fiber `Locals` for downstream middleware. On any auth failure the gateway returns **401** (fail closed). Admin routes under `/admin/v1/auth` support key create/list/revoke (not protected by a separate admin credential in this assignment).

```mermaid
flowchart TD
    Start([Request with Authorization header]) --> Parse[Parse Bearer token]
    Parse -->|missing / malformed| E401a[401 unauthorized]
    Parse --> Hash[SHA-256 hash key]
    Hash --> PG[(Postgres api_keys)]
    PG -->|not found| E401b[401 unauthorized]
    PG --> Row[Load key row]
    Row -->|status != active| E401c[401 unauthorized]
    Row -->|expires_at passed| E401d[401 unauthorized]
    Row --> Profile[HTTP GET profile by profile_id]
    Profile -->|timeout / error| E401e[401 unauthorized]
    Profile --> Ctx[Build AuthContext<br/>tier cohorts feature_flags]
    Ctx --> Next([Next middleware])
```

### 4.2 Rate Limiting

**Algorithm:** Redis-backed **token bucket** (1 token per request), executed atomically via a **Lua script**. **State:** `tokens` + `last_refill` in Redis at `ratelimit:<profile_id>:<tier>`. **Tier limits** come from Postgres `tier_rate_limits` on each check. Limits are per **profile_id**, not per API key. Seeded defaults: free 20 @ 0.33/s, pro 200 @ 3/s, enterprise 2000 @ 30/s. **401 does not consume quota;** authenticated requests that later return 403/404/5xx still do. On Redis errors the service **fail-opens** (allows the request, logs `fail-open`). Rejection returns **429**.

```mermaid
flowchart TD
    Start([AuthContext in Locals]) --> Tier[Read profile_id + tier]
    Tier --> PG[(Postgres tier_rate_limits)]
    PG -->|tier unknown| E500[500 rate_limit_failure]
    PG --> Cap[capacity + refill_rate]
    Cap --> Lua[Redis EVAL token bucket Lua]
    Lua -->|Redis error| Open[Fail-open: allow + log]
    Open --> Next([Next middleware])
    Lua --> Decision{tokens >= 1 ?}
    Decision -->|yes consume 1| Next
    Decision -->|no| E429[429 rate_limit_exceeded]
```

### 4.3 Tier Access Control

Permissions live in `tiers` + `tier_endpoint_permissions`. Each request loads permissions from Postgres, normalizes the route to `METHOD:/v1/.../{param}`, and checks the user's tier. Denial returns **403** `tier_access_denied`.

```mermaid
flowchart TD
    Start([AuthContext + method + path]) --> Norm[Normalize to METHOD:route template]
    Norm --> PG[(Postgres tier_endpoint_permissions)]
    PG --> Index[Build tier → allowed endpoints map]
    Index --> Lookup{User tier allows<br/>normalized route?}
    Lookup -->|yes| Next([Next middleware])
    Lookup -->|no| E403[403 tier_access_denied]
```

**Seeded tier matrix**

| Tier | Endpoints |
|------|-----------|
| free | translate, transliterate |
| pro | free + speech-to-text, text-to-speech, translate/batch |
| enterprise | pro + speech-to-text-translate, agents/create, agents/{id}/analytics |

### 4.4 Feature Gating

CVs in `config_variables` + `config_variable_rules` (JSONB filters on profile_ids, cohorts, tiers). Rules sorted by **priority DESC**; first match wins, else `default_value`. Route → config key bindings are in code (`hardcodedRouteGates()`): speech routes → `speech_to_text_enabled` (deny if `0`); agent routes → `block_inference_for_users` (deny if `1`). Denial returns **403** `feature_gate_denied`.

```mermaid
flowchart TD
    Start([AuthContext + method + path]) --> Bind{Route bound to<br/>config key?}
    Bind -->|no| Next([Next middleware])
    Bind -->|yes| PG[(Postgres config snapshot)]
    PG --> Eval[Evaluate rules by priority<br/>inclusions AND NOT exclusions]
    Eval --> Val[Effective integer value]
    Val --> Deny{Deny rule for this route?}
    Deny -->|speech_to_text_enabled == 0<br/>or block_inference == 1| E403[403 feature_gate_denied]
    Deny -->|allow| Next
```

---

## 5. Data Model

### 5.1 Entity-relationship diagram (PostgreSQL)

Logical relationships. `profile_id` on `api_keys` references the **external profile service** (not a Postgres table). Redis holds runtime rate-limit buckets only.

```mermaid
erDiagram
    api_keys {
        uuid id PK
        char10 profile_id "indexed"
        varchar128 key_hash UK
        varchar16 key_prefix
        varchar20 status
        timestamp created_at
        timestamp expires_at "nullable"
        timestamp last_used_at "nullable"
        timestamp deleted_at "soft delete"
    }

    endpoint_routes {
        uuid id PK
        varchar10 method
        varchar255 public_route
        varchar255 upstream_service
        varchar1024 upstream_base_url
        varchar255 upstream_route
        timestamp created_at
        timestamp updated_at
    }

    tier_rate_limits {
        uuid id PK
        varchar50 tier_name UK
        int bucket_capacity
        decimal refill_rate_per_second
        timestamp created_at
        timestamp updated_at
    }

    tiers {
        uuid id PK
        varchar50 tier_name UK
        timestamp created_at
        timestamp updated_at
    }

    tier_endpoint_permissions {
        uuid id PK
        uuid tier_id FK
        varchar10 method
        varchar255 endpoint_pattern
        timestamp created_at
        timestamp updated_at
    }

    config_variables {
        uuid id PK
        varchar255 key UK
        int default_value
        text description
        timestamp created_at
        timestamp updated_at
    }

    config_variable_rules {
        uuid id PK
        uuid config_variable_id FK
        int priority
        int value
        jsonb filter
        timestamp created_at
        timestamp updated_at
    }

    tiers ||--o{ tier_endpoint_permissions : "tier_id"
    config_variables ||--o{ config_variable_rules : "config_variable_id"
```

**Unique constraints (enforced in schema)**

| Table | Unique key |
|-------|------------|
| `endpoint_routes` | `(method, public_route)` |
| `tier_endpoint_permissions` | `(tier_id, method, endpoint_pattern)` |
| `config_variable_rules` | `(config_variable_id, priority)` |

### 5.2 Runtime state (Redis)

Not stored in Postgres. Created on first request per profile/tier.

```mermaid
erDiagram
  REDIS_BUCKET {
    string key "ratelimit profile_id tier"
    float tokens
    int last_refill "unix timestamp"
  }
```

### 5.3 Request context (in-memory)

Attached after auth; not persisted by the gateway.

```text
AuthContext {
  profile_id: string
  tier: "free" | "pro" | "enterprise"
  status: string
  cohorts: []string
  feature_flags: map[string]bool
}
```

Profile fields (`tier`, `cohorts`, etc.) are sourced from the profile HTTP API on each authenticated request.

### 5.4 Route resolution and proxy

```mermaid
flowchart LR
    Req[Incoming path<br/>GET /v1/agents/abc/analytics] --> Norm[Normalize template<br/>GET:/v1/agents/id/analytics]
    Norm --> Load[(Load endpoint_routes)]
    Load --> Match{Match method +<br/>static or param segments}
    Match -->|found| Build[Substitute path params<br/>append query string]
    Build --> URL[upstream_base_url + upstream_route]
    URL --> HTTP[HTTP forward to upstream]
    Match -->|not found| N404[404 route_not_found]
    Match -->|wrong method| N405[405 method_not_allowed]
```

---

## 6. API Contract

### Client-facing (`/v1/*`)

All require `Authorization: Bearer <api_key>` and pass the full middleware chain. Minimum tier is the lowest tier that includes the endpoint in `tier_endpoint_permissions`; feature gates may further restrict by cohort/profile.

| Method | Path | Min tier (seeded) |
|--------|------|-------------------|
| POST | `/v1/translate` | free |
| POST | `/v1/transliterate` | free |
| POST | `/v1/speech-to-text` | pro |
| POST | `/v1/text-to-speech` | pro |
| POST | `/v1/translate/batch` | pro |
| POST | `/v1/speech-to-text-translate` | enterprise |
| POST | `/v1/agents/create` | enterprise |
| GET | `/v1/agents/{id}/analytics` | enterprise |

### Internal / operational

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| GET | `/health` | none | Liveness + middleware chain hint |
| GET | `/` | none | Service metadata |
| POST | `/admin/v1/auth/keys` | none (assignment) | Create API key |
| GET | `/admin/v1/auth/keys` | none | List API keys |
| POST | `/admin/v1/auth/keys/:id/revoke` | none | Revoke API key |
| GET | `/v1/user/profile/:profile_id` | n/a (mock) | Profile context — gateway internal call |

Mock upstream (`:8090`) mirrors public routes and exposes `GET /_mock/personas` for local testing.

### Decision flow (client `/v1` request)

```mermaid
flowchart TD
    R[Client request] --> A{Auth OK?}
    A -->|no| C401[401]
    A -->|yes| RL{Rate limit OK?}
    RL -->|no| C429[429]
    RL -->|yes| T{Tier allows endpoint?}
    T -->|no| C403a[403 tier_access_denied]
    T -->|yes| F{Feature gate OK?}
    F -->|no| C403b[403 feature_gate_denied]
    F -->|yes| RT{Route found?}
    RT -->|no| C404[404 / 405]
    RT -->|yes| UP{Upstream OK?}
    UP -->|no| C502[502]
    UP -->|yes| C2xx[2xx proxied response]
```

---

## 7. Error Handling

JSON body shape: `{ "error": "<code>", "message": "<human-readable>" }`.

| Condition | HTTP | `error` | Example message |
|-----------|------|---------|-----------------|
| Missing/invalid/expired/revoked API key; profile fetch failure | 401 | `unauthorized` | Invalid or expired API key. |
| Tier not allowed for endpoint | 403 | `tier_access_denied` | Current subscription tier does not allow access to this endpoint. |
| Feature/CV gate denied | 403 | `feature_gate_denied` | Feature is not enabled for this user. |
| Rate limit exceeded | 429 | `rate_limit_exceeded` | Rate limit exceeded for current subscription tier. |
| No route mapping | 404 | `route_not_found` | No route mapping found for this endpoint. |
| Wrong HTTP method for route | 405 | `method_not_allowed` | HTTP method is not allowed for this endpoint. |
| Upstream/proxy failure | 502 | `upstream_failure` | Unable to fetch response from upstream service. |
| Middleware internal error | 500 | `auth_failure`, `rate_limit_failure`, etc. | Context-specific failure message |

---

## 8. What's Mocked / Out of Scope

- **Upstream backends** — `cmd/mock-backends` returns fixed JSON `200` responses; no real translate/speech/agent logic.
- **Profile service** — same mock process (`PROFILE_SERVICE_URL`, default `http://localhost:8090`); personas `profile001`–`profile003` are hardcoded.
- **Auth caching** — no Redis/L1 cache for API keys or auth context (Postgres + HTTP on every request).
- **Admin auth routes** — `/admin/v1/auth/*` are not secured with separate admin credentials.
- **TLS termination** — assumed at ALB/nginx; gateway listens plain HTTP locally.
- **Route → feature-gate bindings** — stored in Go (`hardcodedRouteGates`), not in Postgres.
- **Production ops** — no circuit breakers or retries in code yet.
- **Prometheus metrics** — not wired; Sentry covers traces/spans, not RED metrics dashboards.

---

## 9. Trade-offs & Future Improvements

- **Per-request Postgres reads** for routes, tier policies, tier rate limits, and CV snapshots keep config fresh without cache invalidation; production would use in-memory snapshots, Redis cache-aside, or `LISTEN/NOTIFY` refresh.
- **Auth Redis cache** (key hash + short-TTL auth context) would cut Postgres and profile-service load under high QPS.
- **Fail-open rate limiting** favors availability over strict quota during Redis outages; production should alert and meter `fail-open` events.
- **Feature gate route map in code** is simple for the assignment; a `route_feature_gates` table would let ops change gates without deploys.
- **Horizontal scale** — Redis bucket state is ready; gateway instances are stateless; profile service would need caching at scale.
- **Trace sampling** — `SENTRY_TRACES_SAMPLE_RATE=1.0` is appropriate for local/assignment; production would lower sample rate and add Prometheus for SLO dashboards.
- **GORM / Redis spans** — not instrumented; only HTTP middleware, gateway proxy, and outbound clients appear in Sentry today.

---

## Appendix: Code map

| Concern | Package / entry |
|---------|-----------------|
| Composition | `cmd/api/main.go` |
| Middleware chain | `internal/server/routes.go`, `internal/server/middleware/*.go` |
| Proxy + routes | `internal/usecase/gateway/`, `internal/repository/routes/` |
| Auth | `internal/usecase/auth/`, `internal/repository/auth/`, `external/auth_context_client.go` |
| Rate limit | `internal/usecase/ratelimit/`, `external/ratelimit/redis_store.go` |
| Tier access | `internal/usecase/tieraccess/`, `internal/repository/tieraccess/` |
| Feature gate | `internal/usecase/featuregate/`, `internal/repository/featuregate/` |
| Seeds | `cmd/seed-*`, `make seed-all` |
| Observability | `internal/observability/sentry/` |
| Local runbook | `gateway-service/README.md` |
