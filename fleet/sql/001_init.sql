CREATE TABLE riders (
    id         text PRIMARY KEY,
    name       text NOT NULL,
    blocked    boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE drivers (
    id         text PRIMARY KEY,
    name       text NOT NULL,
    car        text NOT NULL,
    plate      text NOT NULL,
    area       text NOT NULL,
    online     boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX drivers_online_area ON drivers (area) WHERE online;

CREATE TABLE shifts (
    id         text PRIMARY KEY,
    driver_id  text NOT NULL REFERENCES drivers (id),
    started_at timestamptz NOT NULL DEFAULT now(),
    ended_at   timestamptz,
    minutes    integer NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX shifts_one_open ON shifts (driver_id) WHERE ended_at IS NULL;
CREATE INDEX shifts_driver ON shifts (driver_id, started_at DESC);

CREATE TABLE strikes (
    id        text PRIMARY KEY,
    driver_id text NOT NULL REFERENCES drivers (id),
    trip_id   text NOT NULL,
    at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX strikes_driver_at ON strikes (driver_id, at DESC);
