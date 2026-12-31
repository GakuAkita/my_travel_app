CREATE TABLE sessions (
    token_hash TEXT NOT NULL,
    user_id TEXT NOT NULL,
    expire_at TIMESTAMPTZ NOT NULL
)