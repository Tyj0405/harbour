CREATE TABLE users
(
    id                  bigserial PRIMARY KEY,
    username            text        NOT NULL,
    email               varchar(254) UNIQUE,
    phone_number        text UNIQUE,
    hashed_password     text,
    two_factor_required boolean     NOT NULL DEFAULT FALSE,
    created_at          timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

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