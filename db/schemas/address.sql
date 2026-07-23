CREATE TABLE addresses
(
    id           bigserial PRIMARY KEY,
    unit_no      text NOT NULL,
    address1     text NOT NULL,
    address2     text,
    address3     text,
    city         text NOT NULL,
    state        text NOT NULL,
    postcode     text NOT NULL,
    country_code text NOT NULL,
    coordinate   geography
);