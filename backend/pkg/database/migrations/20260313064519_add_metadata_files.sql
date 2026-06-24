-- +goose Up
-- +goose StatementBegin

CREATE TYPE file_type AS ENUM ('photo', 'video', 'other');

CREATE TABLE files (
    id           UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    name         TEXT                     NOT NULL,
    path         TEXT                     NOT NULL,
    type         file_type                NOT NULL,
    content_type VARCHAR(255)             NOT NULL,
    size         FLOAT                    NOT NULL,
    width        INT                      NOT NULL,
    height       INT                      NOT NULL,
    duration     FLOAT,
    uploaded_by  UUID                     NOT NULL,
    uploaded_at  TIMESTAMPTZ              NOT NULL           DEFAULT NOW()
);

CREATE INDEX idx_files_type         ON files (type);
CREATE INDEX idx_files_uploaded_at  ON files (uploaded_at DESC);
CREATE INDEX idx_files_uploaded_by  ON files (uploaded_by);
CREATE INDEX idx_files_width        ON files (width);
CREATE INDEX idx_files_height       ON files (width);
CREATE INDEX idx_files_duration     ON files (width);


CREATE OR REPLACE FUNCTION update_uploaded_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.uploaded_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trig_files_uploaded_at
    BEFORE UPDATE ON files
    FOR EACH ROW
    EXECUTE FUNCTION update_uploaded_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS trig_files_uploaded_at ON files;
DROP FUNCTION IF EXISTS update_uploaded_at();

DROP INDEX IF EXISTS idx_files_duration;
DROP INDEX IF EXISTS idx_files_height;
DROP INDEX IF EXISTS idx_files_type;
DROP INDEX IF EXISTS idx_files_width;
DROP INDEX IF EXISTS idx_files_uploaded_at;
DROP INDEX IF EXISTS idx_files_type;

DROP TABLE IF EXISTS files;
DROP TYPE IF EXISTS file_type;
-- +goose StatementEnd