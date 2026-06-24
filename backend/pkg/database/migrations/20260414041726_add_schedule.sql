-- +goose Up
-- +goose StatementBegin
CREATE TYPE slot_status AS ENUM ('available', 'booked', 'blocked', 'past');

CREATE TABLE schedule_templates (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id     UUID        NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    day_of_week  SMALLINT    NOT NULL CHECK (day_of_week BETWEEN 1 AND 7),
    start_time   TIME        NOT NULL,
    end_time     TIME        NOT NULL,
    price        INT         NOT NULL CHECK (price > 0),
    is_active    BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_template UNIQUE (venue_id, day_of_week, start_time)
);

CREATE TABLE time_slots (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id      UUID        NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    template_id   UUID        REFERENCES schedule_templates(id) ON DELETE SET NULL,
    start_time    TIMESTAMPTZ NOT NULL,
    end_time      TIMESTAMPTZ NOT NULL,
    price         INT         NOT NULL,
    status        slot_status NOT NULL DEFAULT 'available',
    booked_at     TIMESTAMPTZ,
    blocked_until TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_slot UNIQUE (venue_id, start_time)
);

CREATE INDEX idx_time_slots_venue_id ON time_slots (venue_id);
CREATE INDEX idx_time_slots_start_time ON time_slots (start_time);
CREATE INDEX idx_time_slots_status ON time_slots (status);
CREATE INDEX idx_schedule_templates_venue_id ON schedule_templates (venue_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS time_slots;
DROP TABLE IF EXISTS schedule_templates;
DROP TYPE IF EXISTS slot_status;
-- +goose StatementEnd