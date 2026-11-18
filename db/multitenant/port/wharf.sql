CREATE TABLE wharfs
(
    id             bigserial PRIMARY KEY,
    name           text        NOT NULL,
    identification text        NOT NULL,
    area           geometry,
    terminal_id    bigint      NOT NULL REFERENCES terminals (id),
    created_at     timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at     timestamptz
);

