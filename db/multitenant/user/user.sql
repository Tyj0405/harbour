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

-- name: GetUserById :one
SELECT *
FROM users
WHERE deleted_at IS NULL AND id = $1;

-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE deleted_at IS NULL AND username = $1;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE deleted_at IS NULL AND email = $1;

-- name: GetUserByPhoneNumber :one
SELECT *
FROM users
WHERE deleted_at IS NULL AND phone_number = $1;

-- name: BumpJwtVersion :one
UPDATE users
SET jwt_version = MOD(jwt_version + 1, 100)
WHERE deleted_at IS NULL AND id = $1
RETURNING jwt_version;

-- name: InsertUser :one
INSERT INTO users (username, email, display_name, phone_number, hashed_password)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: UpdateUser :exec
UPDATE users
SET username = coalesce(sqlc.narg('username'), username),
    email = coalesce(sqlc.narg('email'), email),
    display_name = CASE WHEN @display_name_do_update::boolean
        THEN sqlc.narg('display_name') ELSE display_name END,
    phone_number = CASE WHEN @phone_number_do_update::boolean
        THEN sqlc.narg('phone_number') ELSE phone_number END,
    hashed_password = coalesce(sqlc.narg('hashed_password'), hashed_password)
WHERE id = $1;

-- name: SoftDeleteUser :exec
UPDATE users
SET deleted_at = current_timestamp
WHERE id = $1;


CREATE VIEW active_user_role_policies_view AS
SELECT u.id,
       u.username,
       u.email,
       u.display_name,
       u.phone_number,
       u.hashed_password,
       u.jwt_version,
       coalesce(json_agg(json_build_object(
               'name', r.name,
               'policies', r.policies
                         )) FILTER (WHERE r.id IS NOT NULL), '[]')::json "roles" -- Youre stinky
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
WHERE deleted_at IS NULL
GROUP BY 1, 2, 3, 4, 5, 6, 7;

-- name: GetUserRoleAndPolicies :one
SELECT *
FROM active_user_role_policies_view
WHERE id = $1;
