CREATE TABLE trips (
    id          text PRIMARY KEY,
    rider_id    text NOT NULL,
    rider_name  text NOT NULL,
    driver_id   text NOT NULL DEFAULT '',
    driver_name text NOT NULL DEFAULT '',
    car         text NOT NULL DEFAULT '',
    plate       text NOT NULL DEFAULT '',
    from_area   text NOT NULL,
    to_area     text NOT NULL,
    note        text NOT NULL DEFAULT '',
    base_fare   integer NOT NULL CHECK (base_fare > 0),
    fare        integer NOT NULL CHECK (fare > 0),
    surge       boolean NOT NULL DEFAULT false,
    promo_code  text NOT NULL DEFAULT '',
    stars       integer NOT NULL DEFAULT 0 CHECK (stars BETWEEN 0 AND 5),
    rated       boolean NOT NULL DEFAULT false,
    status      text NOT NULL CHECK (status IN ('open', 'accepted', 'arrived', 'riding', 'done', 'cancelled')),
    steps       text[] NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (from_area <> to_area)
);

CREATE UNIQUE INDEX trips_rider_out ON trips (rider_id)
    WHERE status IN ('open', 'accepted', 'arrived', 'riding');

CREATE UNIQUE INDEX trips_driver_active ON trips (driver_id)
    WHERE status IN ('accepted', 'arrived', 'riding');

CREATE INDEX trips_open_area ON trips (from_area, created_at) WHERE status = 'open';
CREATE INDEX trips_by_driver ON trips (driver_id, created_at DESC) WHERE driver_id <> '';
CREATE INDEX trips_by_rider ON trips (rider_id, created_at DESC);
