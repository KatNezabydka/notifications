CREATE TABLE IF NOT EXISTS users (
    id         BIGSERIAL PRIMARY KEY,
    username   TEXT        NOT NULL UNIQUE,
    password   TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS notifications (
    id        BIGSERIAL PRIMARY KEY,
    text      TEXT        NOT NULL,
    status    TEXT        NOT NULL DEFAULT 'unread',
    user_id   BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications (user_id);
