-- +goose Up
-- +goose StatementBegin


CREATE TYPE user_role AS ENUM ('client', 'owner', 'admin');

CREATE TABLE users (
    id          UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    email       TEXT                     NOT NULL,
    password    TEXT,
    name        TEXT                     NOT NULL,
    phone       TEXT,
    photo_id    UUID,
    google_id   TEXT,
    role        user_role                NOT NULL           DEFAULT 'client',
    is_blocked  BOOLEAN                  NOT NULL           DEFAULT FALSE,
    missed_visits_count INT,
    blocked_until TIMESTAMPTZ,
    created_at  TIMESTAMPTZ              NOT NULL           DEFAULT NOW(),
    updated_at  TIMESTAMPTZ              NOT NULL           DEFAULT NOW(),
    CONSTRAINT fk_users_photo FOREIGN KEY (photo_id) REFERENCES files(id) ON DELETE SET NULL
);

CREATE UNIQUE INDEX idx_users_email_lower ON users (LOWER(email));
CREATE UNIQUE INDEX idx_users_google_id ON users (google_id) WHERE google_id IS NOT NULL;
CREATE UNIQUE INDEX idx_users_phone_unique ON users (phone);
CREATE INDEX idx_users_role        ON users (role);
CREATE INDEX idx_users_blocked ON users (is_blocked);
CREATE INDEX idx_users_created_at  ON users (created_at DESC);


CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trig_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trig_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at();

DROP INDEX IF EXISTS idx_users_created_at;
DROP INDEX IF EXISTS idx_users_blocked;
DROP INDEX IF EXISTS idx_users_role;
DROP INDEX IF EXISTS idx_users_phone_unique;
DROP INDEX IF EXISTS idx_users_google_id;
DROP INDEX IF EXISTS idx_users_email_lower;

DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS user_role;
-- +goose StatementEnd