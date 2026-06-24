-- +goose Up
-- +goose StatementBegin
CREATE TYPE venue_status AS ENUM ('pending', 'active', 'inactive', 'rejected');

CREATE TYPE sport_type AS ENUM (
    'football', 'basketball', 'volleyball', 'tennis', 'badminton',
    'squash', 'hockey', 'single_combat', 'beach_volleyball', 'gymnastics', 'dancing'
);

CREATE TYPE surface_type AS ENUM (
    'asphalt', 'parquet', 'artificial_grass', 'linoleum', 'laminate',
    'ice', 'sand', 'rubberized', 'priming', 'tatami', 'carpet', 'hard', 'teraflex'
);

CREATE TABLE address_venue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city                VARCHAR(100) NOT NULL,
    street              VARCHAR(255) NOT NULL,
    house_number        VARCHAR(50)  NOT NULL,
    floor               VARCHAR(50),
    city_latitude       DOUBLE PRECISION NOT NULL,
    city_longitude      DOUBLE PRECISION NOT NULL
);


CREATE TABLE venues (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id            UUID NOT NULL,
    name                VARCHAR(255) NOT NULL,
    description         TEXT,
    address_id          UUID NOT NULL,
    latitude            DOUBLE PRECISION NOT NULL,
    longitude           DOUBLE PRECISION NOT NULL,
    phone               VARCHAR(50),
    sport_types         sport_type[]    NOT NULL DEFAULT '{}',
    cloakroom           BOOLEAN NOT NULL DEFAULT FALSE,
    stands              BOOLEAN NOT NULL DEFAULT FALSE,
    shower              BOOLEAN NOT NULL DEFAULT FALSE,
    lighting            BOOLEAN NOT NULL DEFAULT FALSE,
    parking             BOOLEAN NOT NULL DEFAULT FALSE,
    inventory           BOOLEAN NOT NULL DEFAULT FALSE,
    cover_image_id      UUID NOT NULL,
    video_id            UUID,
    price_per_half_hour INT NOT NULL DEFAULT 0,
    length              DOUBLE PRECISION,
    width               DOUBLE PRECISION,
    height              DOUBLE PRECISION,
    surface             surface_type,
    capacity            INT,
    is_indoor           BOOLEAN NOT NULL DEFAULT FALSE,
    status              venue_status    NOT NULL DEFAULT 'pending',
    number_of_reviews INT DEFAULT 0,
    rating_infrastructure DOUBLE PRECISION,
    rating_staff            DOUBLE PRECISION,
    rating_surface          DOUBLE PRECISION,
    average_rating      DOUBLE PRECISION,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_owner_id FOREIGN KEY (owner_id) 
        REFERENCES users(id) ON DELETE RESTRICT,
	CONSTRAINT fk_cover_image FOREIGN KEY (cover_image_id)
		REFERENCES files(id) ON DELETE RESTRICT,
    CONSTRAINT fk_address_venue FOREIGN KEY (address_id)
        REFERENCES address_venue(id) ON DELETE RESTRICT

);

CREATE TABLE venue_images (
    venue_id UUID NOT NULL REFERENCES venues(id) ON DELETE CASCADE,
    file_id  UUID NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    PRIMARY KEY (venue_id, file_id)
);


CREATE INDEX idx_venues_owner_id ON venues (owner_id);
CREATE INDEX idx_venues_status ON venues (status);
CREATE INDEX idx_address_venue ON venues (address_id);
CREATE INDEX idx_venues_sport_types ON venues USING GIN (sport_types);
CREATE INDEX idx_venues_location ON venues (latitude, longitude);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS venue_images;
DROP TABLE IF EXISTS venues;
DROP TABLE IF EXISTS address_venue;
DROP TYPE IF EXISTS venue_status;
DROP TYPE IF EXISTS sport_type;
DROP TYPE IF EXISTS surface_type;
DROP TYPE IF EXISTS file_type;
-- +goose StatementEnd