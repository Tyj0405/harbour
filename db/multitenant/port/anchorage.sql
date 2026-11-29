CREATE TABLE anchorages
(
    id                    bigserial PRIMARY KEY,
    name                  text        NOT NULL,
    identification        text        NOT NULL,
    area                  geometry,
    maximum_length_m      integer,
    maximum_draft_depth_m integer,
    port_id               bigint      NOT NULL REFERENCES ports (id),
    created_at            timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at            timestamptz
);

-- name: CountAnchorage :one
SELECT COUNT(*)
FROM anchorages a
WHERE true
  AND a.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (a.name LIKE '%' || @query || '%' OR a.identification LIKE '%' || @query || '%') -- :if @query
  AND a.port_id = ANY (@port_ids::bigint[]) -- :if @port_ids
;

-- name: ListAnchorages :many
SELECT *
FROM anchorages a
WHERE true
  AND a.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (a.name LIKE '%' || @query || '%' OR a.identification LIKE '%' || @query || '%') -- :if @query
  AND a.port_id = ANY (@port_ids::bigint[])                                            -- :if @port_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetAnchoragesByIds :many
SELECT *
FROM anchorages a
WHERE a.id = ANY (@anchorage_ids::bigint[]);

-- name: InsertAnchorage :one
INSERT INTO anchorages(name, identification, area, maximum_length_m, maximum_draft_depth_m, port_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: UpdateAnchorage :exec
UPDATE anchorages
SET id                    = id
  , name                  = @name                  -- :if @name
  , identification        = @identification        -- :if @identification
  , area                  = @area                  -- :if @area_do_update
  , maximum_length_m      = @maximum_length_m      -- :if @maximum_length_m_do_update
  , maximum_draft_depth_m = @maximum_draft_depth_m -- :if @maximum_draft_depth_m_do_update
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteAnchoragesByIds :exec
UPDATE anchorages
SET deleted_at = current_timestamp
WHERE id = ANY (@anchorage_ids::bigint[])
  AND deleted_at IS NULL;
