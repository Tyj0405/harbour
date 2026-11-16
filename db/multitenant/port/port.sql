CREATE TABLE ports
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    callsign   text        NOT NULL,
    area       box2d       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

