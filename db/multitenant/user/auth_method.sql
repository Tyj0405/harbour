-- name: GetUserTwoFactorAuthenticationMethods :one
SELECT u.id,
       u.email,
       u.phone_number,
       COUNT(sc.id) AS sms_code,
       COUNT(ec.id) AS email_code,
       COUNT(ap.id) AS authenticator_app,
       COUNT(bc.id) AS backup_code
FROM users u
         LEFT JOIN sms_codes sc ON u.id = sc.user_id
         LEFT JOIN email_codes ec ON u.id = ec.user_id
         LEFT JOIN authenticator_apps ap ON u.id = ap.user_id
         LEFT JOIN backup_codes bc ON u.id = bc.user_id
WHERE u.id = $1
GROUP BY 1, 2, 3;

-- name: ListUser2FAMethods :many
SELECT u.id,
       u.email,
       u.phone_number,
       COUNT(sc.id) AS sms_code,
       COUNT(ec.id) AS email_code,
       COUNT(ap.id) AS authenticator_app,
       COUNT(bc.id) AS backup_code
FROM users u
         LEFT JOIN sms_codes sc ON u.id = sc.user_id
         LEFT JOIN email_codes ec ON u.id = ec.user_id
         LEFT JOIN authenticator_apps ap ON u.id = ap.user_id
         LEFT JOIN backup_codes bc ON u.id = bc.user_id
WHERE u.id = ANY(@user_ids::bigint[])
  AND u.deleted_at IS NULL  -- :if @hide_soft_deleted
GROUP BY 1, 2, 3;

CREATE TABLE sms_codes
(
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL UNIQUE REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp
);

-- name: GetUserSmsCode :one
SELECT *
FROM sms_codes
WHERE user_id = $1;

-- name: RemoveUserSmsCode :exec
DELETE
FROM sms_codes
WHERE user_id = $1;

CREATE TABLE email_codes
(
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL UNIQUE REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp
);

-- name: GetUserEmailCode :one
SELECT *
FROM email_codes
WHERE user_id = $1;

-- name: InsertEmailCode :exec
INSERT INTO email_codes (user_id)
VALUES ($1);

-- name: RemoveUserEmailCode :exec
DELETE
FROM email_codes
WHERE user_id = $1;

CREATE TABLE authenticator_apps
(
    id         bigserial PRIMARY KEY,
    user_id    bigint      NOT NULL UNIQUE REFERENCES users (id),
    name       text        NOT NULL,
    secret     text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT current_timestamp
);

-- name: GetUserAuthenticatorApp :one
SELECT *
FROM authenticator_apps
WHERE user_id = $1;

-- name: InsertAuthenticationApp :exec
INSERT INTO authenticator_apps (user_id, name, secret)
VALUES ($1, $2, $3);

-- name: RemoveUserAuthenticatorApp :exec
DELETE
FROM authenticator_apps
WHERE user_id = $1;

CREATE TABLE backup_codes
(
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id),
    code    text   NOT NULL,
    UNIQUE (user_id, code)
);

-- name: GetUserBackupCodes :many
SELECT *
FROM backup_codes
WHERE user_id = $1;

-- name: InsertUserBackupCode :exec
INSERT INTO backup_codes (user_id, code)
VALUES ($1, $2);

-- name: DeleteUserBackupCodes :exec
DELETE
FROM backup_codes
WHERE user_id = $1;

-- name: UseBackupCode :execrows
DELETE
FROM backup_codes
WHERE user_id = $1
  AND code = $2;

CREATE TABLE temporary_one_time_codes
(
    id           bigserial PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users (id),
    code         text        NOT NULL,
    generated_at timestamptz NOT NULL DEFAULT current_timestamp,
    expire_at    timestamptz NOT NULL,
    used         boolean              DEFAULT FALSE
);

-- name: CreateOneTimeCode :one
INSERT INTO temporary_one_time_codes (code, user_id, expire_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UseOneTimeCode :execrows
UPDATE temporary_one_time_codes
SET used = true
WHERE NOT used
  AND user_id = $1
  AND code = $2
  AND expire_at > $3;

