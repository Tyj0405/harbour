CREATE TABLE containers
(
    id         bigserial PRIMARY KEY,
    cin        char(11)    NOT NULL, -- https://www.bic-code.org/identification-number/
    size_id    bigint      NOT NULL REFERENCES container_standardized_sizes (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TABLE container_standardized_sizes
(
    id        bigserial PRIMARY KEY,
    width_ft  integer NOT NULL,
    length_ft integer NOT NULL,
    height_ft integer NOT NULL
);

CREATE TABLE container_cargos
(
    container_id bigint NOT NULL REFERENCES containers (id),
    cargo_id     bigint NOT NULL REFERENCES cargos (id),
    PRIMARY KEY (container_id, cargo_id)
);
