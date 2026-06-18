-- Core schema for the marketplace access-code MVP.
-- gen_random_uuid() is built into PostgreSQL core (>= v13); no extension needed.

CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    anon_id     UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    status      TEXT NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS plans (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name              TEXT NOT NULL,
    duration_days     INT  NOT NULL,
    device_limit      INT  NOT NULL DEFAULT 1,
    traffic_limit_gb  INT,                       -- NULL => unlimited
    status            TEXT NOT NULL DEFAULT 'active',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS code_batches (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                 TEXT,
    plan_id              UUID NOT NULL REFERENCES plans(id),
    quantity             INT  NOT NULL,
    source_channel       TEXT NOT NULL DEFAULT 'marketplace',
    marketplace_name     TEXT,
    sku_name             TEXT,
    status               TEXT NOT NULL DEFAULT 'ready',  -- ready | exported | revoked
    notes                TEXT,
    generated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    exported_at          TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS access_codes (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    batch_id               UUID NOT NULL REFERENCES code_batches(id),
    plan_id                UUID NOT NULL REFERENCES plans(id),
    lookup_index           BYTEA NOT NULL UNIQUE,          -- HMAC(pepper_lookup, normalized)
    code_hash              BYTEA NOT NULL,                 -- HMAC(pepper_hash, normalized)
    code_sealed            BYTEA,                          -- AES-GCM(plaintext); NULLed after export
    code_prefix            TEXT NOT NULL,
    masked_code            TEXT NOT NULL,
    source_channel         TEXT NOT NULL,
    status                 TEXT NOT NULL DEFAULT 'generated',
    -- generated | exported | listed | redeemed | expired_unredeemed | revoked | refunded | blocked
    generated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    exported_at            TIMESTAMPTZ,
    redeemed_at            TIMESTAMPTZ,
    redeemed_by_user_id    UUID REFERENCES users(id),
    expires_unredeemed_at  TIMESTAMPTZ,
    revoked_at             TIMESTAMPTZ,
    revoke_reason          TEXT
);

CREATE INDEX IF NOT EXISTS idx_access_codes_batch  ON access_codes (batch_id, status);
CREATE INDEX IF NOT EXISTS idx_access_codes_prefix ON access_codes (code_prefix);

CREATE TABLE IF NOT EXISTS subscriptions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL UNIQUE REFERENCES users(id), -- one subscription row per user
    plan_id           UUID NOT NULL REFERENCES plans(id),
    active_from       TIMESTAMPTZ NOT NULL,
    active_until      TIMESTAMPTZ NOT NULL,
    status            TEXT NOT NULL DEFAULT 'active',
    source_code_id    UUID REFERENCES access_codes(id),
    device_limit      INT NOT NULL,
    traffic_limit_gb  INT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS redemption_events (
    id              BIGSERIAL PRIMARY KEY,
    code_id         UUID REFERENCES access_codes(id),
    user_id         UUID REFERENCES users(id),
    ip_hash         BYTEA,
    user_agent_hash BYTEA,
    success         BOOLEAN NOT NULL,
    failure_reason  TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_redemption_events_created ON redemption_events (created_at);

CREATE TABLE IF NOT EXISTS audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    actor_type  TEXT NOT NULL,
    actor_id    TEXT,
    action      TEXT NOT NULL,
    entity_type TEXT,
    entity_id   TEXT,
    metadata    JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
