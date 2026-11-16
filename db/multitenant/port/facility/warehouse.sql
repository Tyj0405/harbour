CREATE TABLE warehouses
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    area       box2d       NOT NULL,
    wharf_id   bigint      NOT NULL REFERENCES wharfs (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TABLE warehouse_cargos
(
    warehouse_id bigint      NOT NULL REFERENCES warehouses (id),
    cargo_id     bigint      NOT NULL REFERENCES cargos (id),
    entered_at   timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (warehouse_id, cargo_id)
);