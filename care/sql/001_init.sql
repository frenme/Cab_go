CREATE TABLE complaints (
    id         text PRIMARY KEY,
    trip_id    text NOT NULL UNIQUE,
    rider_id   text NOT NULL,
    driver_id  text NOT NULL,
    body       text NOT NULL,
    status     text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX complaints_by_driver ON complaints (driver_id, created_at DESC);

CREATE TABLE lost_items (
    id         text PRIMARY KEY,
    trip_id    text NOT NULL UNIQUE,
    rider_id   text NOT NULL,
    driver_id  text NOT NULL,
    item       text NOT NULL,
    status     text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'found', 'back')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX lost_items_by_rider ON lost_items (rider_id, created_at DESC);
