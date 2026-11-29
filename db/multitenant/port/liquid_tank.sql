CREATE TABLE liquid_tanks
(
    id               bigserial PRIMARY KEY,
    name             text        NOT NULL,
    area             geometry,
    maximum_volume_l integer     NOT NULL,
    wharf_id         bigint      NOT NULL REFERENCES wharfs (id),
    created_at       timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at       timestamptz
);

-- name: CountLiquidTank :one
SELECT COUNT(*)
FROM liquid_tanks lt
WHERE true
  AND lt.deleted_at IS NULL               -- :if @hide_soft_deleted
  AND (lt.name LIKE '%' || @query || '%') -- :if @query
  AND lt.wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
;

-- name: ListLiquidTanks :many
SELECT *
FROM liquid_tanks lt
WHERE true
  AND lt.deleted_at IS NULL                    -- :if @hide_soft_deleted
  AND (lt.name LIKE '%' || @query || '%')      -- :if @query
  AND lt.wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetLiquidTanksByIds :many
SELECT *
FROM liquid_tanks lt
WHERE lt.id = ANY (@liquidTank_ids::bigint[]);

-- name: InsertLiquidTank :one
INSERT INTO liquid_tanks(name, area, maximum_volume_l, wharf_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateLiquidTank :exec
UPDATE liquid_tanks
SET id               = id
  , name             = @name             -- :if @name
  , area             = @area             -- :if @area_do_update
  , maximum_volume_l = @maximum_volume_l -- :if @maximum_volume_l
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteLiquidTanksByIds :exec
UPDATE liquid_tanks
SET deleted_at = current_timestamp
WHERE id = ANY (@liquid_tank_ids::bigint[])
  AND deleted_at IS NULL;
