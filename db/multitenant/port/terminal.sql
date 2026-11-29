CREATE TYPE terminal_type AS ENUM ('cargo', 'passenger');

CREATE TABLE terminals
(
    id         bigserial PRIMARY KEY,
    name       text          NOT NULL,
    type       terminal_type NOT NULL,
    area       geometry,
    port_id    bigint        NOT NULL REFERENCES ports (id),
    created_at timestamptz   NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

-- name: CountTerminal :one
SELECT COUNT(*)
FROM terminals t
WHERE true
  AND t.deleted_at IS NULL               -- :if @hide_soft_deleted
  AND (t.name LIKE '%' || @query || '%') -- :if @query
  AND t.port_id = ANY (@port_ids::bigint[]) -- :if @port_ids
;

-- name: ListTerminals :many
SELECT *
FROM terminals t
WHERE true
  AND t.deleted_at IS NULL                  -- :if @hide_soft_deleted
  AND (t.name LIKE '%' || @query || '%')    -- :if @query
  AND t.port_id = ANY (@port_ids::bigint[]) -- :if @port_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetTerminalsByIds :many
SELECT *
FROM terminals t
WHERE t.id = ANY (@terminal_ids::bigint[]);

-- name: InsertTerminal :one
INSERT INTO terminals(name, type, area, port_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateTerminal :exec
UPDATE terminals
SET id   = id
  , name = @name -- :if @name
  , type = @type -- :if @type
  , area = @area -- :if @area_do_update
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteTerminalsByIds :exec
UPDATE terminals
SET deleted_at = current_timestamp
WHERE id = ANY (@terminal_ids::bigint[])
  AND deleted_at IS NULL;
