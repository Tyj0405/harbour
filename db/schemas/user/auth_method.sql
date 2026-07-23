-- name: GetUserAuthenticationMethods :one
SELECT sqlc.embed(u),
       COUNT(up.id) AS username_password,
       COUNT(ep.id) AS email_password,
       COUNT(sc.id) AS sms_code,
       COUNT(ec.id) AS email_code,
       COUNT(ap.id) AS authenticator_app,
       COUNT(bc.id) AS backup_code
FROM users u
         LEFT JOIN username_passwords up ON u.id = up.user_id
         LEFT JOIN email_passwords ep ON u.id = ep.user_id
         LEFT JOIN sms_codes sc ON u.id = sc.user_id
         LEFT JOIN email_codes ec ON u.id = ec.user_id
         LEFT JOIN authenticator_apps ap ON u.id = ap.user_id
         LEFT JOIN backup_codes bc ON u.id = bc.user_id
WHERE u.id = $1
GROUP BY u.id, username, email, phone_number, hashed_password, two_factor_required, created_at;

CREATE TABLE username_passwords
(
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users (id)
);

CREATE TABLE email_passwords
(
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users (id)
);

CREATE TABLE sms_codes
(
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users (id)
);

CREATE TABLE email_codes
(
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users (id)
);

CREATE TABLE authenticator_apps
(
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL UNIQUE REFERENCES users (id),
    name    text   NOT NULL,
    secret  text   NOT NULL
);

-- name: GetUserAuthenticatorApp :one
SELECT *
FROM authenticator_apps
WHERE user_id = $1;

CREATE TABLE backup_codes
(
    id      bigserial PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id),
    code    text   NOT NULL,
    UNIQUE (user_id, code)
);

-- name: InsertBackupCode :exec
INSERT INTO backup_codes (user_id, code)
VALUES ($1, $2);

-- name: UseBackupCode :execrows
DELETE
FROM backup_codes
WHERE user_id = $1
  AND code = $2;

CREATE TABLE temporary_one_time_codes
(
    id        bigserial PRIMARY KEY,
    user_id   bigint      NOT NULL REFERENCES users (id),
    code      text        NOT NULL,
    expire_at timestamptz NOT NULL,
    used      boolean DEFAULT FALSE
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
  AND expire_at < $3;

