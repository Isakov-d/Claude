# Access-Code Backend MVP

Smallest working backend for **marketplace-sold prepaid access codes**.

It proves exactly one flow:

> Admin generates codes → admin exports codes (once) → user redeems a code → backend
> activates a subscription → user checks subscription status.

This is **not** the VPN product. There is no VPN provisioning, mobile app, payment
integration, marketplace API, reseller dashboard, or Telegram bot here — by design.

- Language: **Go 1.24**
- Database: **PostgreSQL 16**
- API: REST/JSON
- Migrations: embedded SQL, applied on startup (advisory-locked, safe under concurrency)

## Security model (why codes are safe)

A code is a bearer token, so the design assumes it can leak and protects accordingly:

- Codes are high-entropy: `RUVA-XXXXX-XXXXX-XXXXX`, 15 random chars over a 31-symbol
  unambiguous alphabet (`ABCDEFGHJKMNPQRSTUVWXYZ23456789`, no `I L O 0 1`) ≈ **74 bits**.
- **Plaintext is never persisted in cleartext.** We store:
  - `lookup_index = HMAC-SHA256(CODE_PEPPER_LOOKUP, normalized_code)` (unique, for O(1) lookup)
  - `code_hash = HMAC-SHA256(CODE_PEPPER_HASH, normalized_code)` (constant-time compared)
  - `code_prefix` + `masked_code` (non-secret, support only)
- For the **one-time export**, each code is held AES-256-GCM-sealed in `code_sealed`.
  After export that column is set to `NULL`, so the plaintext becomes unrecoverable.
  (If an export is lost: revoke the batch and generate a new one.)
- Full codes are **never logged**. Redemption is atomic (`SELECT … FOR UPDATE`), so a
  code can never be redeemed twice. Failed redemptions are rate-limited per IP / test id.
- Peppers, seal key and admin key all come from environment variables.

## Quick start (Docker Compose)

```bash
docker compose up --build
# app on http://localhost:8080, Postgres on 5432
```

Then run the full flow (needs `python3` for JSON parsing):

```bash
BASE_URL=http://localhost:8080 ADMIN_KEY=change-me-admin-key ./scripts/curl_flow.sh
```

## Quick start (local Go + local Postgres)

```bash
# 1. Create database + user (once)
createuser accesscode --pwprompt        # password: accesscode
createdb  accesscode -O accesscode

# 2. Configure
cp .env.example .env && set -a && . ./.env && set +a

# 3. Run (migrations + seed apply automatically on boot)
go run ./cmd/server

# 4. In another shell:
ADMIN_KEY=change-me-admin-key ./scripts/curl_flow.sh
```

The default **"30 Day Access"** plan (`id 0000…0001`, 30 days, 2 devices) is seeded by migration.

## Configuration (environment variables)

| Var | Default | Notes |
|---|---|---|
| `DATABASE_URL` | `postgres://accesscode:accesscode@127.0.0.1:5432/accesscode?sslmode=disable` | |
| `HTTP_ADDR` | `:8080` | |
| `ADMIN_API_KEY` | `dev-admin-key` (warns) | sent as `X-Admin-Key` on `/admin/*` |
| `CODE_PEPPER_LOOKUP` | `dev-lookup-pepper` (warns) | HMAC key for lookup index |
| `CODE_PEPPER_HASH` | `dev-hash-pepper` (warns) | HMAC key for code hash |
| `CODE_SEAL_KEY` | `dev-seal-key` (warns) | derives AES-256 key for one-time export |
| `RATE_LIMIT_MAX` | `5` | failed redemptions per window |
| `RATE_LIMIT_WINDOW` | `10m` | |

## API

### Admin (require header `X-Admin-Key`)

| Method & path | Purpose |
|---|---|
| `POST /admin/plans` | create a plan |
| `GET /admin/plans` | list plans |
| `POST /admin/code-batches` | generate a batch — body `{plan_id, quantity, source_channel?, marketplace_name?, sku_name?}` |
| `GET /admin/code-batches` | list batches |
| `POST /admin/code-batches/{batch_id}/export` | export plaintext as CSV **exactly once** |
| `GET /admin/code-batches/{batch_id}/codes` | list masked codes + statuses |
| `POST /admin/code-batches/{batch_id}/revoke` | revoke all un-redeemed codes — body `{reason?}` |
| `POST /admin/codes/{code_id}/revoke` | revoke one un-redeemed code — body `{reason?}` |
| `GET /admin/users` | list recent users |

### App / user

| Method & path | Purpose |
|---|---|
| `POST /auth/anonymous` | create anonymous user → `{user_id, anon_id, token}` |
| `POST /codes/redeem` | redeem — body `{code, user_id?}` + optional `Authorization: Bearer <token>` |
| `GET /subscription/status` | `?user_id=` or `Authorization: Bearer <token>` |
| `GET /healthz` | health check |

Redemption error codes: `INVALID`, `ALREADY_USED`, `EXPIRED`, `REVOKED`, `REFUNDED`,
`BLOCKED`, `RATE_LIMITED`.

### Subscription extension behaviour

- No active subscription → `active_from = now`, `active_until = now + duration`.
- Active subscription → `active_until += duration` (stacking).
- Expired subscription → restart from now.
- One subscription row per user; no upgrades/downgrades/billing (MVP).

## Tests

Integration tests need a throwaway Postgres database. Run **serially** (`-p 1`) because
all packages share one test DB:

```bash
createdb accesscode_test -O accesscode
TEST_DATABASE_URL="postgres://accesscode:accesscode@127.0.0.1:5432/accesscode_test?sslmode=disable" \
  go test -p 1 ./...
```

Pure-unit tests (code generation, masking, sealing, rate limiter) run without a database.

Coverage maps to the spec: generation count & uniqueness, plaintext-not-stored,
export-once / export-twice-fails, redemption creates subscription, double-redeem fails,
second code extends, revoked code rejected, invalid code logs a failure event,
concurrent double-spend has a single winner, and rate limiting.

## Project layout

```
cmd/server          entrypoint
internal/config     env configuration
internal/codes      code generation, normalization, HMAC, AES sealing
internal/store      schema migration + all DB logic (batches, export, redemption)
internal/httpapi    REST handlers + rate limiter
migrations          embedded SQL (0001 schema, 0002 seed plan)
scripts/curl_flow.sh end-to-end smoke test
```
