CREATE TABLE unit_of_measures
(
    id           bigserial PRIMARY KEY,
    abbreviation text NOT NULL,
    description  text NOT NULL
);

CREATE TABLE unit_of_measure_conversions
(
    id              bigserial PRIMARY KEY,
    convert_from_id bigint  NOT NULL REFERENCES unit_of_measures (id),
    convert_into_id bigint  NOT NULL REFERENCES unit_of_measures (id),
    factor          decimal NOT NULL CHECK ( factor > 0 ),
    UNIQUE (convert_from_id, convert_into_id)
);

--- https://en.wikipedia.org/wiki/Units_of_measurement_in_transportation#Freight
INSERT INTO unit_of_measures(abbreviation, description)
VALUES ('unit', 'One single logical instance of item');
--- WIP add default uoms