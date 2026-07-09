-- Initial schema for the webcam-studio CRM.
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('admin','producer','operator','model')),
    name          TEXT NOT NULL DEFAULT '',
    telegram_id   TEXT,
    avatar_url    TEXT,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE producers (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    studio_name TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id)
);

CREATE TABLE operators (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    producer_id UUID NOT NULL REFERENCES producers(id) ON DELETE CASCADE,
    nickname    TEXT NOT NULL DEFAULT '',
    phone       TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id)
);
CREATE INDEX idx_operators_producer ON operators(producer_id);

CREATE TABLE models (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID REFERENCES users(id) ON DELETE SET NULL,
    producer_id       UUID NOT NULL REFERENCES producers(id) ON DELETE CASCADE,
    name              TEXT NOT NULL DEFAULT '',
    nickname          TEXT NOT NULL DEFAULT '',
    platform_username TEXT,
    is_active         BOOLEAN NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_models_producer ON models(producer_id);

CREATE TABLE shifts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    producer_id  UUID NOT NULL REFERENCES producers(id) ON DELETE CASCADE,
    operator_id  UUID NOT NULL REFERENCES operators(id) ON DELETE CASCADE,
    date         DATE NOT NULL,
    start_time   TEXT NOT NULL,
    end_time     TEXT NOT NULL,
    platform     TEXT NOT NULL DEFAULT '',
    status       TEXT NOT NULL DEFAULT 'scheduled'
                 CHECK (status IN ('scheduled','active','completed','missed','late')),
    actual_start TIMESTAMPTZ,
    actual_end   TIMESTAMPTZ,
    tokens_total INTEGER NOT NULL DEFAULT 0,
    income_usd   NUMERIC(12,2) NOT NULL DEFAULT 0,
    notes        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_shifts_date ON shifts(date);
CREATE INDEX idx_shifts_producer ON shifts(producer_id);
CREATE INDEX idx_shifts_operator ON shifts(operator_id);
CREATE INDEX idx_shifts_status ON shifts(status);

CREATE TABLE shift_models (
    shift_id UUID NOT NULL REFERENCES shifts(id) ON DELETE CASCADE,
    model_id UUID NOT NULL REFERENCES models(id) ON DELETE CASCADE,
    PRIMARY KEY (shift_id, model_id)
);

CREATE TABLE token_events (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shift_id          UUID NOT NULL REFERENCES shifts(id) ON DELETE CASCADE,
    operator_id       UUID NOT NULL REFERENCES operators(id) ON DELETE CASCADE,
    tokens_delta      INTEGER NOT NULL DEFAULT 0,
    tokens_cumulative INTEGER NOT NULL DEFAULT 0,
    platform          TEXT NOT NULL DEFAULT '',
    recorded_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_token_events_shift ON token_events(shift_id);

CREATE TABLE notifications (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       TEXT NOT NULL,
    title      TEXT NOT NULL,
    body       TEXT NOT NULL DEFAULT '',
    is_read    BOOLEAN NOT NULL DEFAULT FALSE,
    channel    TEXT NOT NULL DEFAULT 'in_app',
    link       TEXT,
    sent_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_notifications_user ON notifications(user_id, is_read);

CREATE TABLE user_settings (
    user_id         UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    notify_telegram BOOLEAN NOT NULL DEFAULT FALSE,
    notify_push     BOOLEAN NOT NULL DEFAULT TRUE,
    notify_email    BOOLEAN NOT NULL DEFAULT FALSE,
    telegram_chat_id TEXT
);

-- API keys used by the browser extension (per operator).
CREATE TABLE api_keys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operator_id UUID NOT NULL REFERENCES operators(id) ON DELETE CASCADE,
    key_hash    TEXT NOT NULL UNIQUE,
    label       TEXT NOT NULL DEFAULT 'extension',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ
);
CREATE INDEX idx_api_keys_operator ON api_keys(operator_id);
