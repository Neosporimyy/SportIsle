-- +goose Up
-- +goose StatementBegin
CREATE TABLE reviews (
    id UUID                 PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID NOT NULL,
    user_name               VARCHAR(255) NOT NULL,
    user_photo_id           UUID,
    venue_id                UUID NOT NULL,
    booking_id              UUID NOT NULL,
    rating_infrastructure   INT NOT NULL,
    rating_staff            INT NOT NULL,
    rating_surface          INT NOT NULL,
    rating                  DOUBLE PRECISION NOT NULL,
    comment                 VARCHAR(255) NOT NULL,
    response                VARCHAR(255),
    response_at             TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_user_id FOREIGN KEY (user_id)
        REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT fk_venue_id FOREIGN KEY (venue_id)
        REFERENCES venues(id) ON DELETE RESTRICT,
    CONSTRAINT fk_booking_id FOREIGN KEY (booking_id)
        REFERENCES bookings(id) ON DELETE RESTRICT
);

CREATE INDEX idx_review_user_id ON reviews (user_id);
CREATE INDEX idx_review_venue_id ON reviews (venue_id);
CREATE INDEX idx_review_booking_id ON reviews (booking_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS reviews;
-- +goose StatementEnd