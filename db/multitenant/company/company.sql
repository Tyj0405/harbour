CREATE TABLE companies
(
    id                bigserial PRIMARY KEY,
    name              text         NOT NULL,
    registration_code text         NOT NULL,
    email             varchar(254) NOT NULL,
    phone_number      text         NOT NULL,
    created_at        timestamptz  NOT NULL DEFAULT current_timestamp,
    deleted_at        timestamptz
);

CREATE TABLE company_addresses
(
    company_id bigint NOT NULL REFERENCES companies (id),
    address_id bigint NOT NULL REFERENCES addresses (id),
    PRIMARY KEY (company_id, address_id)
);

CREATE TABLE company_profile_images
(
    company_id bigint NOT NULL REFERENCES companies (id),
    file_id    bigint NOT NULL REFERENCES files (id),
    PRIMARY KEY (company_id, file_id)
);

-- name: ListShippingCompanyOptions :many
SELECT id, name
FROM companies
WHERE deleted_at IS NULL
ORDER BY name, id;

-- name: CountCompanies :one
SELECT COUNT(*)
FROM companies c
WHERE TRUE
  AND c.deleted_at IS NULL -- :if @hide_soft_deleted
  AND (c.name LIKE '%' || @query || '%' OR c.registration_code LIKE '%' || @query || '%') -- :if @query
;

-- name: ListCompanies :many
SELECT *
FROM companies c
WHERE TRUE
  AND c.deleted_at IS NULL                                                                -- :if @hide_soft_deleted
  AND (c.name LIKE '%' || @query || '%' OR c.registration_code LIKE '%' || @query || '%') -- :if @query
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetCompanyAddressesByIds :many
SELECT ca.company_id, sqlc.embed(a)
FROM company_addresses ca
         JOIN addresses a on ca.address_id = a.id
WHERE id = ANY (@company_ids::bigint[]);

-- name: GetCompanyById :one
SELECT *
FROM companies c
WHERE id = $1
  AND c.deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: SoftDeleteCompany :exec
UPDATE companies
SET deleted_at = current_timestamp
WHERE id = $1;

-- name: InsertCompany :one
INSERT INTO companies (name, registration_code, email, phone_number)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateCompany :exec
UPDATE companies
SET id                = id
  , name              = @name              -- :if @name
  , registration_code = @registration_code -- :if @registration_code
  , email             = @email             -- :if @email
  , phone_number      = @phone_number      -- :if @phone_number
WHERE id = $1
  AND deleted_at IS NULL;

MERGE INTO company_addresses old
USING (SELECT unnest($1::bigint[]) "address_id") new
ON old.company_id = $2 AND old.address_id = new.address_id
WHEN NOT MATCHED BY TARGET THEN
    INSERT VALUES ($2, new.address_id)
WHEN NOT MATCHED BY SOURCE AND old.company_id = $2 THEN
    DELETE;
