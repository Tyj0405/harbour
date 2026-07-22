CREATE TABLE warehouses
(
    id       bigserial PRIMARY KEY,
    name     text   NOT NULL,
    wharf_id bigint NOT NULL REFERENCES wharfs (id)
);

CREATE TABLE warehouse_cargos
(
    warehouse_id bigint      NOT NULL REFERENCES warehouses (id),
    cargo_id     bigint      NOT NULL REFERENCES cargos (id),
    entered_at   timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (warehouse_id, cargo_id)
);

CREATE TABLE liquid_tanks
(
    id               bigserial PRIMARY KEY,
    name             text    NOT NULL,
    maximum_volume_l integer NOT NULL,
    wharf_id         bigint  NOT NULL REFERENCES wharfs (id)
);

CREATE TABLE container_yards
(
    id       bigserial PRIMARY KEY,
    name     text   NOT NULL,
    wharf_id bigint NOT NULL REFERENCES wharfs (id)
);

CREATE TABLE container_yard_containers
(
    container_yard_id bigint      NOT NULL REFERENCES container_yards (id),
    container_id      bigint      NOT NULL REFERENCES containers (id),
    entered_at        timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (container_yard_id, container_id)
);
