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
    coordinate   geometry
);

-- name: ListShippingAddressOptions :many
SELECT id,
       concat_ws(', ', NULLIF(unit_no, ''), NULLIF(address1, ''), NULLIF(address2, ''),
                 NULLIF(address3, ''), NULLIF(city, ''), NULLIF(state, ''),
                 NULLIF(postcode, ''), NULLIF(country_code, ''))::text AS formatted_address
FROM addresses
ORDER BY city, address1, id;
