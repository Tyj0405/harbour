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

-- name: InsertAddress :one
INSERT INTO addresses (unit_no, address1, address2, address3, city, state, postcode, country_code, coordinate)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;

-- name: UpdateAddress :exec
UPDATE addresses
SET id           = id
  , unit_no      = @unit_no      -- :if @unit_no
  , address1     = @address1     -- :if @address1
  , address2     = @address2     -- :if @address2_do_update
  , address3     = @address3     -- :if @address3_do_update
  , city         = @city         -- :if @city
  , state        = @state        -- :if @state
  , postcode     = @postcode     -- :if @postcode
  , country_code = @country_code -- :if @country_code
  , coordinate   = @coordinate   -- :if @coordinate_do_update
WHERE id = $1;
