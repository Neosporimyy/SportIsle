-- +goose Up
-- +goose StatementBegin
CREATE TYPE booking_status AS ENUM ('pending', 'confirmed', 'completed', 'cancelled');
CREATE TYPE payment_status AS ENUM ('pending', 'on_site', 'paid', 'refunded', 'failed');

CREATE TABLE bookings (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID           NOT NULL,
    user_email     VARCHAR(255)   NOT NULL,
    number_of_participants INT    NOT NULL,
    venue_id       UUID           NOT NULL REFERENCES venues(id) ON DELETE RESTRICT,
    venue_name     VARCHAR(255)   NOT NULL,
    start_time     TIMESTAMPTZ    NOT NULL,
    end_time       TIMESTAMPTZ    NOT NULL,
    duration       INT            NOT NULL CHECK (duration > 0),
    time_slot_ids  UUID[]         NOT NULL DEFAULT '{}',
    total_price    INT            NOT NULL CHECK (total_price > 0),
    booking_number VARCHAR(255)   NOT NULL,
    status         booking_status NOT NULL DEFAULT 'pending',
    payment_status payment_status NOT NULL DEFAULT 'pending',
    payment_id     VARCHAR(255),
    cancel_reason  TEXT,
    cancelled_by   UUID,
    cancelled_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_user_id FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT fk_venue_id FOREIGN KEY (venue_id)
        REFERENCES venues(id) ON DELETE RESTRICT

);

CREATE INDEX idx_bookings_user_id ON bookings (user_id);
CREATE INDEX idx_bookings_venue_id ON bookings (venue_id);
CREATE INDEX idx_bookings_status ON bookings (status);
CREATE INDEX idx_bookings_payment_status ON bookings (payment_status);
CREATE INDEX idx_bookings_start_time ON bookings (start_time);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS bookings;
DROP TYPE IF EXISTS booking_status;
DROP TYPE IF EXISTS payment_status;
-- +goose StatementEnd