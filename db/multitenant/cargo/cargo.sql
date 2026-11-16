CREATE TABLE cargos
(
    id                 bigserial PRIMARY KEY,
    name               text        NOT NULL,
    description        text        NOT NULL,
    quantity           decimal     NOT NULL,
    unit_of_measure_id bigint      NOT NULL REFERENCES unit_of_measures (id),
    unit_height_m      decimal     NOT NULL,
    unit_width_m       decimal     NOT NULL,
    unit_length_m      decimal     NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at         timestamptz
);