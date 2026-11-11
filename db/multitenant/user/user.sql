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