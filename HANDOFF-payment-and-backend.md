# Handoff — Russia-Focused VPN: Payment Strategy + Access-Code Backend MVP

**Audience:** the next agent/engineer who will test, verify, and extend this work.
**Status:** Build Pass 1 (access-code backend) is complete, tested end-to-end, and merged to the default branch.
**Repository:** `Isakov-d/Claude` · default branch: `claude/russia-vpn-payment-research-0ri705` · working branch: `claude/russia-vpn-payment-research-vt0vow`

> Note: This handoff covers the *payment-path research line* (Passes 2–5) and the
> *code-redemption backend build* (Build Pass 1). A separate parallel research
> effort lives in [`russia-vpn-research/`](russia-vpn-research/) (executive summary,
> distribution, routing/protocols, competitor matrix, infra/unit-economics, legal).
> The two are complementary; this document does **not** restate that folder.

---

## 1. What this project is

A Russia-focused selective VPN/access app (YouTube, Telegram, Instagram, Discord,
X, Spotify, Netflix, etc.). The app is **free** and only does **account activation +
access-code redemption** — it never processes payments. Payments happen **outside the
app** via digital-goods marketplaces / resellers. Crypto, foreign-card-only, and
Apple/Google billing are explicitly out of scope.

The single most important external fact driving the design:

- **Apple and Google in-app billing are unavailable inside Russia** (Google Play
  suspended RU-disbursement seller services Dec 2024; Apple billing off since 2022,
  fully cut by Apr 2026). So code-redemption isn't a preference — it's the only
  workable activation model.
- **Russia's 281-FZ (in force 1 Sept 2025)** makes *advertising/popularizing*
  VPN-circumvention an administrative offense (fines up to 500k₽ for legal entities).
  Consequence: Russian marketplaces actively hide/suppress "VPN" listings. Any
  marketplace listing must use **neutral framing** ("internet-access app activation
  code"), never "VPN / обход блокировок / bypass."

---

## 2. Research summary (Passes 2–5) — conclusions only

These passes were analysis (delivered in the working session). Key conclusions:

**Pass 2 — Payment legality / structure.** Direct Russian acquiring is a dead end for
a US-person-owned company: the smoothest rails (YooKassa→Sber, T-Pay→T-Bank) route
through **SDN-listed banks**, and OFAC's **50% Rule** makes those PSPs themselves
blocked. The viable shape is an **independent reseller/merchant-of-record** that owns
the Russian-payment relationship, while the foreign company sells **wholesale license
keys B2B** and is paid via a non-SDN/payment-agent channel. **OFAC GL 25G** authorizes
the *internet-communications service*, but does **not** bless transacting with a blocked
bank — payment plumbing, not the VPN itself, is where sanctions risk lives. (Several
points still require a sanctions-lawyer opinion — flagged below.)

**Pass 3 — Real partners.** A ready-made ecosystem already resells foreign digital
goods to Russians for rubles: "оплата зарубежных подписок" services (ПиплБот, Spoteeq,
Oplatym, etc.), digital-goods marketplaces (Plati/Digiseller, GGSel), VPN "shop-bot"
operators, and Western/CIS MoRs (Paymentwall, 2Checkout, PayPro Global, Dodo). Best
first contacts: Paymentwall (clean international settlement), a foreign-subscription
reseller, and a Plati/Digiseller listing.

**Pass 4 — Backend design.** Spec for the channel-agnostic code system: the **code is a
bearer token**, so high entropy + hash-at-rest + one-time redemption + rate limiting +
batch revocation. Marketplace = store; our backend = license validator. (This spec is
what Build Pass 1 implements.)

**Pass 5 — Marketplace validation.** Plati/Digiseller has the right *mechanics*
(automatic unique-code delivery, escrow, WebMoney→card foreign payout) but **elevated
policy risk** post-281-FZ (it hides "vpn" search). Recommendation: pilot the marketplace
with neutral framing, but treat the **independent reseller channel as the durable path**.
Verdict: build the backend now (done), pilot the marketplace, keep a reseller fallback.

---

## 3. What was built (Build Pass 1) — the access-code backend

A minimal **Go 1.24 + PostgreSQL 16** REST backend proving exactly:

> admin generates codes → exports once → user redeems → subscription activates → status.

It deliberately contains **no** VPN provisioning, mobile app, payment/marketplace
integration, reseller dashboard, or bot.

**All files live under [`access-code-backend/`](access-code-backend/):**

| File | Purpose |
|---|---|
| [`README.md`](access-code-backend/README.md) | Setup, API reference, security model, test instructions |
| [`cmd/server/main.go`](access-code-backend/cmd/server/main.go) | Entrypoint (config load, migrate, serve, graceful shutdown) |
| [`internal/config/config.go`](access-code-backend/internal/config/config.go) | Env-var configuration (DB URL, secrets, rate limits) |
| [`internal/codes/codes.go`](access-code-backend/internal/codes/codes.go) | Code generation, normalization, HMAC, AES-GCM sealing |
| [`internal/codes/codes_test.go`](access-code-backend/internal/codes/codes_test.go) | Unit tests (format, uniqueness, masking, seal roundtrip) |
| [`internal/store/store.go`](access-code-backend/internal/store/store.go) | Migrations + all DB logic (batches, export, redemption, subs) |
| [`internal/store/store_test.go`](access-code-backend/internal/store/store_test.go) | Integration tests (redeem, double-spend, extend, revoke…) |
| [`internal/httpapi/server.go`](access-code-backend/internal/httpapi/server.go) | REST handlers, admin auth, user resolution |
| [`internal/httpapi/ratelimit.go`](access-code-backend/internal/httpapi/ratelimit.go) | In-memory failed-attempt rate limiter |
| [`internal/httpapi/ratelimit_test.go`](access-code-backend/internal/httpapi/ratelimit_test.go) | Rate-limiter unit tests |
| [`internal/httpapi/server_test.go`](access-code-backend/internal/httpapi/server_test.go) | End-to-end HTTP flow + rate-limit integration tests |
| [`migrations/0001_init.sql`](access-code-backend/migrations/0001_init.sql) | Schema (7 tables + indexes) |
| [`migrations/0002_seed.sql`](access-code-backend/migrations/0002_seed.sql) | Seeds the default "30 Day Access" plan |
| [`migrations/embed.go`](access-code-backend/migrations/embed.go) | Embeds SQL into the binary |
| [`Dockerfile`](access-code-backend/Dockerfile) | Multi-stage build, distroless non-root runtime |
| [`docker-compose.yml`](access-code-backend/docker-compose.yml) | app + Postgres for local dev |
| [`.env.example`](access-code-backend/.env.example) | Sample configuration |
| [`scripts/curl_flow.sh`](access-code-backend/scripts/curl_flow.sh) | End-to-end smoke test via curl |

### Architecture
`client/curl → HTTP API (Go) → PostgreSQL`. Migrations apply on startup (guarded by a
Postgres advisory lock so parallel processes/tests can't race on schema creation).

### Data model (7 tables)
`users`, `plans`, `code_batches`, `access_codes`, `subscriptions`, `redemption_events`,
`audit_logs`. One subscription row per user (mutated on redeem).

### Security model (the important part)
- Codes: `RUVA-XXXXX-XXXXX-XXXXX`, 15 random chars over a 31-symbol unambiguous
  alphabet (`ABCDEFGHJKMNPQRSTUVWXYZ23456789`, no `I L O 0 1`) ≈ **74 bits**.
- **No plaintext at rest.** Stored: `lookup_index = HMAC-SHA256(pepper1, normalized)`
  (unique, O(1) lookup), `code_hash = HMAC-SHA256(pepper2, normalized)` (constant-time
  compare), plus non-secret `code_prefix` / `masked_code`.
- **One-time export**: codes are AES-256-GCM-sealed in `code_sealed` *only* between
  generation and the single export; after export that column is `NULL`'d, making
  plaintext unrecoverable. (Lost export → revoke batch + regenerate.)
- Atomic redemption (`SELECT … FOR UPDATE`) → **no double-spend**. Full codes are
  never logged. Failed attempts are rate-limited per IP/test-id. All secrets come from
  env vars.

### API surface
Admin (`X-Admin-Key`): `POST/GET /admin/plans`, `POST/GET /admin/code-batches`,
`POST /admin/code-batches/{id}/export`, `GET /admin/code-batches/{id}/codes`,
`POST /admin/code-batches/{id}/revoke`, `POST /admin/codes/{id}/revoke`, `GET /admin/users`.
App: `POST /auth/anonymous`, `POST /codes/redeem`, `GET /subscription/status`, `GET /healthz`.
Redeem error codes: `INVALID, ALREADY_USED, EXPIRED, REVOKED, REFUNDED, BLOCKED, RATE_LIMITED`.

---

## 4. Verification status (what I actually ran)

Verified on this machine against a real PostgreSQL 16 instance:

| Check | Result |
|---|---|
| `go build ./...` | ✅ pass |
| `go vet ./...` | ✅ pass |
| `gofmt -l .` | ✅ clean |
| Unit tests (`codes`, `httpapi` limiter) | ✅ pass |
| Integration tests (`store`, `httpapi`) | ✅ pass |
| Live `curl_flow.sh` end-to-end | ✅ pass (batch→export→redeem→extend; 2nd export & double-redeem correctly 409) |
| DB inspection: full plaintext code present? | ✅ none (only prefix/masked + two 32-byte HMACs) |
| DB inspection: `code_sealed` after export | ✅ all `NULL` (plaintext unrecoverable) |
| Server logs contain a full code? | ✅ none |

Spec-mapped tests included: generation count & uniqueness, plaintext-not-stored,
export-once/export-twice-fails, redeem-creates-subscription, double-redeem-fails,
second-code-extends, revoked-code-rejected, invalid-code-logs-failure,
concurrent-double-spend-single-winner, rate-limiting.

---

## 5. How to test and verify it yourself

```bash
git clone <repo> && cd access-code-backend

# Option A — Docker (simplest)
docker compose up --build
BASE_URL=http://localhost:8080 ADMIN_KEY=change-me-admin-key ./scripts/curl_flow.sh

# Option B — local Go + local Postgres
createuser accesscode --pwprompt        # password: accesscode
createdb  accesscode -O accesscode
cp .env.example .env && set -a && . ./.env && set +a
go run ./cmd/server
# then, in another shell:
ADMIN_KEY=change-me-admin-key ./scripts/curl_flow.sh

# Tests (run serially; all packages share one test DB)
createdb accesscode_test -O accesscode
TEST_DATABASE_URL="postgres://accesscode:accesscode@127.0.0.1:5432/accesscode_test?sslmode=disable" \
  go test -p 1 -count=1 ./...
```

A green `curl_flow.sh` plus green `go test -p 1 ./...` confirms the whole MVP.

---

## 6. Known limitations / explicitly out of scope (by design for Build Pass 1)

- No VPN credential provisioning (WireGuard/OpenVPN) yet — redemption activates a
  subscription record only.
- No mobile/desktop client UI — API + curl only.
- No payment, marketplace API, reseller, or Telegram-bot integration.
- No email login (anonymous accounts only).
- No automated refund/chargeback handling, no unredeemed-code expiry cron, no device
  registration enforcement (fields exist; logic deferred).
- Rate limiter is in-memory (single instance); fine for MVP, needs shared store to scale.
- Dev-default secrets warn loudly — real deployments must set strong env values.

---

## 7. Open questions to resolve before scaling

**Needs provider confirmation:**
- Plati/Digiseller: will they allow a neutral (non-VPN) activation-code SKU, and pay
  out to a foreign account (WebMoney→card path)?
- Paymentwall / 2Checkout / PayPro / Dodo: current RU-buyer coverage, VPN-category
  stance, payout terms, KYB.
- Foreign-subscription resellers (ПиплБот/Spoteeq/Oplatym): will they buy *new*
  wholesale SKUs; settlement bank/country?

**Needs legal (sanctions) confirmation:**
- Does GL 25G cover *collecting revenue* for the authorized service, or only delivery?
- Where is the line between a legitimately independent reseller and prohibited
  "facilitation" for a US-person owner?
- SDN + 50%-Rule screening of every settlement bank/PSP in the receipt chain.

---

## 8. Proposed next steps (ranked)

1. **Validation gate (parallel, non-code):** sanctions-lawyer opinion on GL 25G /
   facilitation, and outreach to 2–3 partners (Paymentwall + one reseller + Plati). This
   gates everything commercial; start it now.
2. **Marketplace pilot (Build Pass 5):** neutral listing + a 50–100 code batch from this
   backend; measure redemption/refund/moderation. Tests the channel cheaply.
3. **Milestone 2 — Admin dashboard:** thin web UI over the existing admin API (batches,
   export, code/user/subscription lookup, revoke, basic stats).
4. **Milestone 3 — App redeem screen:** minimal client ("Enter access code" + status),
   wiring `/auth/anonymous`, `/codes/redeem`, `/subscription/status`.
5. **Milestone 4 — VPN credential hook:** issue/expire a credential when a subscription
   activates (protocol-agnostic interface; WireGuard first).
6. **Hardening:** secrets manager, unredeemed-code expiry cron, refund/revocation
   automation, device-limit enforcement, shared-store rate limiting, observability.

**Recommended immediate move:** kick off step 1 (legal + outreach) in parallel with
step 3 (app redeem screen) — the backend is ready to support both.
