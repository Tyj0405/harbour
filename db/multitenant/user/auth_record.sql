CREATE TABLE user_auth_records
(
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    ip_address VARCHAR(45) NOT NULL
);

-- name: GetUserAuthRecords :many
SELECT *
FROM user_auth_records
WHERE user_id = $1;

-- name: CreateAuthRecord :exec
INSERT INTO user_auth_records (user_id, ip_address)
VALUES ($1, $2);
