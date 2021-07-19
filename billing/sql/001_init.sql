CREATE TABLE promos (
    code       text PRIMARY KEY,
    off        integer NOT NULL CHECK (off BETWEEN 1 AND 10),
    max_uses   integer NOT NULL DEFAULT 20 CHECK (max_uses > 0),
    used       integer NOT NULL DEFAULT 0 CHECK (used >= 0),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE redemptions (
    trip_id    text PRIMARY KEY,
    code       text NOT NULL REFERENCES promos (code),
    off        integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE receipts (
    id         text PRIMARY KEY,
    trip_id    text NOT NULL UNIQUE,
    rider_id   text NOT NULL,
    driver_id  text NOT NULL,
    fare       integer NOT NULL CHECK (fare > 0),
    tip        integer NOT NULL DEFAULT 0 CHECK (tip BETWEEN 0 AND 30),
    method     text NOT NULL CHECK (method IN ('cash', 'card')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX receipts_by_driver ON receipts (driver_id, created_at DESC);
