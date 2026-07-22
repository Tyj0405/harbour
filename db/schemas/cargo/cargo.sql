CREATE TABLE cargos
(
    id            bigserial PRIMARY KEY,
    name          text    NOT NULL,
    description   text    NOT NULL,
    quantity      unit    NOT NULL,
    unit_height_m decimal NOT NULL,
    unit_width_m  decimal NOT NULL,
    unit_length_m decimal NOT NULL
);