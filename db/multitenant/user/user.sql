CREATE TABLE users
(
    id              bigserial PRIMARY KEY,
    username        text UNIQUE NOT NULL,
    email           varchar(254) UNIQUE,
    display_name    varchar(50),
    phone_number    text UNIQUE,
    hashed_password text,
    jwt_version     integer     NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at      timestamptz
);

-- name: CountUser :one
SELECT COUNT(*)
FROM users
WHERE TRUE
  AND deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: GetUserById :one
SELECT *
FROM users
WHERE id = $1
  AND deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE username = $1
  AND deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1
  AND deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: GetUserByPhoneNumber :one
SELECT *
FROM users
WHERE phone_number = $1
  AND deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: BumpJwtVersion :one
UPDATE users
SET jwt_version = MOD(jwt_version + 1, 100)
WHERE deleted_at IS NULL
  AND id = $1
RETURNING jwt_version;

-- name: ListUsers :many
SELECT *
FROM users
WHERE TRUE
  AND deleted_at IS NULL                                                               -- :if @hide_soft_deleted
  AND (username LIKE '%' || @query || '%' OR display_name LIKE '%' || @query || '%')   -- :if @query
  AND id IN (SELECT user_id FROM user_roles WHERE role_id = ANY (@role_ids::bigint[])) -- :if @role_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: InsertUser :one
INSERT INTO users (username, email, display_name, phone_number, hashed_password)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: UpdateUser :exec
UPDATE users
SET id              = id
  , username        = @username        -- :if @username
  , email           = @email           -- :if @email
  , display_name    = @display_name    -- :if @display_name_do_update
  , phone_number    = @phone_number    -- :if @phone_number_do_update
  , hashed_password = @hashed_password -- :if @hashed_password
WHERE id = $1;

-- name: SoftDeleteUser :exec
UPDATE users
SET deleted_at = current_timestamp
WHERE id = $1;

-- name: GetUserRoleAndPolicies :one
SELECT u.id,
       u.username,
       u.email,
       u.display_name,
       u.phone_number,
       u.hashed_password,
       u.jwt_version,
       coalesce(json_agg(json_build_object(
               'id', r.id,
               'name', r.name,
               'policies', r.policies
                         )) FILTER (WHERE r.id IS NOT NULL), '[]')::json "roles"
FROM users u
         LEFT JOIN user_roles ur ON ur.user_id = u.id
         LEFT JOIN (SELECT r.id,
                           r.name,
                           coalesce(json_agg(json_build_object(
                                   'resource', rp.resource,
                                   'action', rp.action
                                             )) FILTER ( WHERE rp.role_id IS NOT NULL ), '[]')::json "policies"
                    FROM roles r
                             LEFT JOIN roles_policies rp ON rp.role_id = r.id
                    GROUP BY 1, 2) r ON r.id = ur.role_id
WHERE u.id = $1
  AND u.deleted_at IS NULL -- :if @hide_soft_deleted
GROUP BY 1, 2, 3, 4, 5, 6, 7;
