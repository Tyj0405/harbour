CREATE TABLE tenants
(
    id         bigserial PRIMARY KEY,
    identifier text        NOT NULL UNIQUE,
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- name: GetTenantById :one
SELECT *
FROM tenants
WHERE id = $1;

-- name: GetTenantByIdentifier :one
SELECT *
FROM tenants
WHERE identifier = $1;
