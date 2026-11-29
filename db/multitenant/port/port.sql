CREATE TABLE ports
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    callsign   text        NOT NULL,
    area       geometry,
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

-- name: CountPorts :one
SELECT COUNT(*)
FROM ports p
WHERE true
  AND p.deleted_at IS NULL -- :if @hide_soft_deleted
  AND (p.name LIKE '%' || @query || '%' OR p.callsign LIKE '%' || @query || '%') -- :if @query
;

-- name: ListPorts :many
SELECT *
FROM ports p
WHERE true
  AND p.deleted_at IS NULL                                                       -- :if @hide_soft_deleted
  AND (p.name LIKE '%' || @query || '%' OR p.callsign LIKE '%' || @query || '%') -- :if @query
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetPortsByIds :many
SELECT *
FROM ports p
WHERE id = ANY (@port_ids::bigint[]);

-- name: InsertPort :one
INSERT INTO ports (name, callsign, area)
VALUES ($1, $2, $3)
RETURNING id;

-- name: UpdatePort :exec
UPDATE ports
SET id       = id
  , name     = @name     -- :if @name
  , callsign = @callsign -- :if @callsign
  , area     = @area     -- :if @area_do_update
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeletePortsByIds :exec
UPDATE ports
SET deleted_at = current_timestamp
WHERE id = ANY (@port_ids::bigint[])
  AND deleted_at IS NULL;
