CREATE TABLE berths
(
    id             bigserial PRIMARY KEY,
    name           text        NOT NULL,
    identification text        NOT NULL,
    area           geometry,
    maximum_dwt    integer     NOT NULL,
    wharf_id       bigint      NOT NULL REFERENCES wharfs (id),
    created_at     timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at     timestamptz
);

CREATE TABLE berth_supported_vessel_types
(
    berth_id    bigint      NOT NULL REFERENCES berths (id),
    vessel_type vessel_type NOT NULL,
    PRIMARY KEY (berth_id, vessel_type)
);

-- name: CountBerth :one
SELECT COUNT(*)
FROM berths b
WHERE true
  AND b.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (b.name LIKE '%' || @query || '%' OR b.identification LIKE '%' || @query || '%') -- :if @query
  AND b.wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
;

-- name: ListBerths :many
SELECT *
FROM berths a
WHERE true
  AND a.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (a.name LIKE '%' || @query || '%' OR a.identification LIKE '%' || @query || '%') -- :if @query
  AND a.wharf_id = ANY (@wharf_ids::bigint[])                                          -- :if @wharf_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetBerthsByIds :many
SELECT *
FROM berths a
WHERE id = ANY (@berth_ids::bigint[]);

-- name: InsertBerth :one
INSERT INTO berths(name, identification, area, maximum_dwt, wharf_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: UpdateBerth :exec
UPDATE berths
SET id             = id
  , name           = @name           -- :if @name
  , identification = @identification -- :if @identification
  , area           = @area           -- :if @area_do_update
  , maximum_dwt    = @maximum_dwt    -- :if @maximum_dwt
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteBerthsByIds :exec
UPDATE berths
SET deleted_at = current_timestamp
WHERE id = ANY (@berth_ids::bigint[])
  AND deleted_at IS NULL;
