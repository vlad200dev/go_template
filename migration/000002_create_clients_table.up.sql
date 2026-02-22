CREATE TABLE IF NOT EXISTS profiles
(
    id         SERIAL PRIMARY KEY,
    user_id     NUMERIC NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    logo       VARCHAR(255)
);