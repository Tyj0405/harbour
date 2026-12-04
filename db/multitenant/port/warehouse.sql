CREATE TABLE warehouses
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    area       geometry,
    wharf_id   bigint      NOT NULL REFERENCES wharfs (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TABLE warehouse_cargos
(
    warehouse_id bigint      NOT NULL REFERENCES warehouses (id),
    cargo_id     bigint      NOT NULL REFERENCES cargos (id),
    entered_at   timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (warehouse_id, cargo_id)
);

-- name: CountWarehouse :one
SELECT COUNT(*)
FROM warehouses w
WHERE true
  AND w.deleted_at IS NULL               -- :if @hide_soft_deleted
  AND (w.name LIKE '%' || @query || '%') -- :if @query
  AND w.wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
;

-- name: ListWarehouses :many
SELECT *
FROM warehouses w
WHERE true
  AND w.deleted_at IS NULL                    -- :if @hide_soft_deleted
  AND (w.name LIKE '%' || @query || '%')      -- :if @query
  AND w.wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetWarehousesByIds :many
SELECT *
FROM warehouses w
WHERE w.id = ANY (@warehouse_ids::bigint[]);

-- name: InsertWarehouse :one
INSERT INTO warehouses(name, area, wharf_id)
VALUES ($1, $2, $3)
RETURNING id;

-- name: UpdateWarehouse :exec
UPDATE warehouses
SET id   = id
  , name = @name -- :if @name
  , area = @area -- :if @area_do_update
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteWarehousesByIds :exec
UPDATE warehouses
SET deleted_at = current_timestamp
WHERE id = ANY (@warehouse_ids::bigint[])
  AND deleted_at IS NULL;

-- name: ListWarehouseCargos :many
SELECT wc.*, sqlc.embed(c), sqlc.embed(uom)
FROM warehouse_cargos wc
         JOIN cargos c ON wc.cargo_id = c.id
         JOIN unit_of_measures uom ON uom.id = c.unit_of_measure_id
WHERE true
  AND c.deleted_at IS NULL                             -- :if @hide_soft_deleted
  AND wc.warehouse_id = ANY (@warehouse_ids::bigint[]) -- :if @warehouse_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');
