CREATE TABLE users
(
    id                  bigserial PRIMARY KEY,
    username            text UNIQUE NOT NULL,
    email               varchar(254) UNIQUE,
    display_name        varchar(50),
    phone_number        text UNIQUE,
    hashed_password     text,
    two_factor_required boolean     NOT NULL DEFAULT FALSE,
    jwt_version         integer     NOT NULL DEFAULT 0,
    created_at          timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- name: GetUserById :one
SELECT *
FROM users
WHERE id = $1;

-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE username = $1;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1;

-- name: GetUserByPhoneNumber :one
SELECT *
FROM users
WHERE phone_number = $1;

-- name: BumpJwtVersion :exec
UPDATE users
SET jwt_version = MOD(jwt_version + 1, 100)
WHERE id = $1;

-- name: InsertUser :one
INSERT INTO users (username, email, display_name, phone_number, hashed_password)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

CREATE VIEW user_role_policies_view AS
SELECT u.id,
       u.username,
       u.email,
       u.display_name,
       u.phone_number,
       u.hashed_password,
       u.two_factor_required,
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
GROUP BY 1, 2, 3, 4, 5, 6, 7, 8;

-- name: GetUserRoleAndPolicies :one
SELECT * FROM user_role_policies_view WHERE id = $1;
