CREATE TABLE channels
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


-- name: CountChannel :one
SELECT COUNT(*)
FROM channels c
WHERE true
  AND c.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (c.name LIKE '%' || @query || '%' OR c.identification LIKE '%' || @query || '%') -- :if @query
  AND c.port_id = ANY (@port_ids::bigint[]) -- :if @port_ids
;

-- name: ListChannels :many
SELECT *
FROM channels c
WHERE true
  AND c.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (c.name LIKE '%' || @query || '%' OR c.identification LIKE '%' || @query || '%') -- :if @query
  AND c.port_id = ANY (@port_ids::bigint[])                                            -- :if @port_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetChannelsByIds :many
SELECT *
FROM channels c
WHERE c.id = ANY (@channel_ids::bigint[]);

-- name: InsertChannel :one
INSERT INTO channels(name, identification, area, maximum_length_m, maximum_draft_depth_m, port_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;

-- name: UpdateChannel :exec
UPDATE channels
SET id                    = id
  , name                  = @name                  -- :if @name
  , identification        = @identification        -- :if @identification
  , area                  = @area                  -- :if @area_do_update
  , maximum_length_m      = @maximum_length_m      -- :if @maximum_length_m_do_update
  , maximum_draft_depth_m = @maximum_draft_depth_m -- :if @maximum_draft_depth_m_do_update
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteChannelsByIds :exec
UPDATE channels
SET deleted_at = current_timestamp
WHERE id = ANY (@channel_ids::bigint[]);
