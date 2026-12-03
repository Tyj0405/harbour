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

-- name: GetPortsBoundingBox :one
SELECT ST_AsGeoJson(ST_SetSRID(ST_Extent(t.area), 2249))::json
FROM (SELECT p.id "port_id", p.area, p.deleted_at
      FROM ports p
      UNION ALL
      SELECT a.port_id, a.area, a.deleted_at
      FROM anchorages a
      UNION ALL
      SELECT c.port_id, c.area, c.deleted_at
      FROM channels c
      UNION ALL
      SELECT t.port_id, t.area, t.deleted_at
      FROM terminals t
      UNION ALL
      SELECT t.port_id, w.area, w.deleted_at
      FROM wharfs w
               JOIN terminals t on t.id = w.terminal_id
      UNION ALL
      SELECT t.port_id, b.area, b.deleted_at
      FROM berths b
               JOIN wharfs w on w.id = b.wharf_id
               JOIN terminals t on t.id = w.terminal_id
      UNION ALL
      SELECT t.port_id, cy.area, cy.deleted_at
      FROM container_yards cy
               JOIN wharfs w on w.id = cy.wharf_id
               JOIN terminals t on t.id = w.terminal_id
      UNION ALL
      SELECT t.port_id, lt.area, lt.deleted_at
      FROM liquid_tanks lt
               JOIN wharfs w on w.id = lt.wharf_id
               JOIN terminals t on t.id = w.terminal_id
      UNION ALL
      SELECT t.port_id, wh.area, wh.deleted_at
      FROM warehouses wh
               JOIN wharfs w on w.id = wh.wharf_id
               JOIN terminals t on t.id = w.terminal_id) t
WHERE true
  AND t.deleted_at IS NULL -- :if @hide_soft_deleted
  AND t.port_id = ANY (@port_ids::bigint[]) -- :if @port_ids
;
