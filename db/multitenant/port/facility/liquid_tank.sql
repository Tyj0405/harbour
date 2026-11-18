CREATE TABLE liquid_tanks
(
    id               bigserial PRIMARY KEY,
    name             text        NOT NULL,
    area             geometry,
    maximum_volume_l integer     NOT NULL,
    wharf_id         bigint      NOT NULL REFERENCES wharfs (id),
    created_at       timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at       timestamptz
);