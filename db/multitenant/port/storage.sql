-- name: CountStorages :one
SELECT COUNT(*)
FROM (SELECT id, 'warehouse' "type", name, wharf_id, deleted_at
      FROM warehouses
      UNION
      SELECT id, 'container_yard', name, wharf_id, deleted_at
      FROM container_yards
      UNION
      SELECT id, 'liquid_tank', name, wharf_id, deleted_at
      FROM liquid_tanks) t
WHERE true
  AND deleted_at IS NULL                    -- :if @hide_soft_deleted
  AND (name LIKE '%' || @query || '%')      -- :if @query
  AND wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
  AND type = ANY (@storage_types::text[]) -- :if @storage_types
;

-- name: ListStorages :many
SELECT *
FROM (SELECT id,
             'warehouse'                                                     "type",
             name,
             area,
             wharf_id,
             (SELECT COUNT(*) FROM warehouse_cargos WHERE warehouse_id = id) "usage",
             deleted_at,
             created_at
      FROM warehouses
      UNION
      SELECT id,
             'container_yard',
             name,
             area,
             wharf_id,
             (SELECT COUNT(*) FROM container_yard_containers WHERE container_yard_id = id),
             deleted_at,
             created_at
      FROM container_yards
      UNION
      SELECT id,
             'liquid_tank',
             name,
             area,
             wharf_id,
             maximum_volume_l,
             deleted_at,
             created_at
      FROM liquid_tanks) t
WHERE true
  AND deleted_at IS NULL                    -- :if @hide_soft_deleted
  AND (name LIKE '%' || @query || '%')      -- :if @query
  AND wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
  AND type = ANY (@storage_types::text[])   -- :if @storage_types
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');
