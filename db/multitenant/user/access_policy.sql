CREATE TABLE roles
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    remarks    text,
    created_by bigint      NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TYPE policy_action AS ENUM ('allow', 'deny');

CREATE TABLE roles_policies
(
    role_id    bigint        NOT NULL REFERENCES roles (id),
    resource   bigint        NOT NULL,
    action     policy_action NOT NULL,
    created_by bigint        NOT NULL REFERENCES users (id),
    created_at timestamptz   NOT NULL DEFAULT current_timestamp,
    PRIMARY KEY (role_id, resource)
);

CREATE TABLE user_roles
(
    user_id bigint NOT NULL REFERENCES users (id),
    role_id bigint NOT NULL REFERENCES roles (id),
    PRIMARY KEY (user_id, role_id)
);

-- name: CountRole :one
SELECT COUNT(*)
FROM roles r
WHERE TRUE
  AND r.deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: ListRoles :many
SELECT sqlc.embed(r), sqlc.embed(u)
FROM roles r
         JOIN users u ON u.id = r.created_by
WHERE TRUE
  AND r.deleted_at IS NULL -- :if @hide_soft_deleted
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: ListRolesByIds :many
SELECT sqlc.embed(r), sqlc.embed(u)
FROM roles r
         JOIN users u ON u.id = r.created_by
WHERE r.id = ANY(@role_ids::bigint[])
  AND r.deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: GetRoleById :one
SELECT sqlc.embed(r), sqlc.embed(u)
FROM roles r
         JOIN users u ON u.id = r.created_by
WHERE r.id = $1
  AND r.deleted_at IS NULL -- :if @hide_soft_deleted
;

-- name: ListRolePoliciesByIds :many
SELECT sqlc.embed(rp), sqlc.embed(u)
FROM roles_policies rp
         JOIN users u ON u.id = rp.created_by
WHERE rp.role_id = ANY (@role_ids::bigint[]);

-- name: ListUserRolesByIds :many
SELECT *
FROM user_roles
WHERE user_id = ANY (@user_ids::bigint[]);

-- name: InsertRole :one
INSERT INTO roles (name, remarks, created_by)
VALUES ($1, $2, $3)
RETURNING id;

-- name: SoftDeleteRole :exec
UPDATE roles
SET deleted_at = current_timestamp
WHERE id = $1;

-- name: UpdateRole :exec
UPDATE roles
SET id      = id
  , name    = @name    -- :if @name
  , remarks = @remarks -- :if @remarks_do_update
WHERE id = $1;
