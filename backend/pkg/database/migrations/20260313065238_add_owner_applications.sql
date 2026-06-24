-- +goose Up
-- +goose StatementBegin
CREATE TYPE application_status AS ENUM ('pending', 'approved', 'rejected');

CREATE TABLE owner_applications (
    id           UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name         TEXT                     NOT NULL,
    venue_name   TEXT                     NOT NULL,
    city         VARCHAR(100)             NOT NULL,
    street       VARCHAR(100)             NOT NULL,
    house_number VARCHAR(50)              NOT NULL,
    floor        VARCHAR(50),
    phone        TEXT                     NOT NULL,
    email        TEXT                     NOT NULL,
    status       application_status       NOT NULL DEFAULT 'pending',
	reason       TEXT,
	cancel_at 	 TIMESTAMPTZ,              
    created_at   TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ              NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_owner_applications_status        ON owner_applications (status);
CREATE INDEX idx_owner_applications_created_at    ON owner_applications (created_at DESC);
CREATE INDEX idx_owner_applications_email_lower   ON owner_applications (LOWER(email));
CREATE UNIQUE INDEX idx_owner_applications_email_unique_lower 
    ON owner_applications (LOWER(email));

CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trig_owner_applications_updated_at
    BEFORE UPDATE ON owner_applications
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at();

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trig_owner_applications_updated_at ON owner_applications;
DROP FUNCTION IF EXISTS update_updated_at();

DROP INDEX IF EXISTS idx_owner_applications_email_unique_lower;
DROP INDEX IF EXISTS idx_owner_applications_email_lower;
DROP INDEX IF EXISTS idx_owner_applications_created_at;
DROP INDEX IF EXISTS idx_owner_applications_status;

DROP TABLE IF EXISTS owner_applications;

DROP TYPE IF EXISTS application_status;

-- +goose StatementEnd