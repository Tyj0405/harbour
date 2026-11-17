-- name: AllFilesExist :one
SELECT NOT EXISTS(
    SELECT 1
    FROM unnest(sqlc.arg(file_ids)::bigint[]) requested(file_id)
    WHERE NOT EXISTS(SELECT 1 FROM files WHERE files.id = requested.file_id)
);

-- name: CreateContainerCargosBatch :exec
INSERT INTO container_cargos (container_id, cargo_id)
SELECT sqlc.arg(container_id)::bigint, cargo_id
FROM unnest(sqlc.arg(cargo_ids)::bigint[]) cargo_id;

-- name: ListContainerCargoReferencesBatch :many
SELECT relation.container_id,
       cargo.id AS cargo_id,
       cargo.name AS cargo_name
FROM container_cargos relation
         JOIN cargos cargo ON cargo.id = relation.cargo_id
WHERE relation.container_id = ANY (sqlc.arg(container_ids)::bigint[])
ORDER BY relation.container_id, cargo.name, cargo.id;

-- name: ListCargoCompanyReferencesBatch :many
SELECT related.cargo_id,
       company.id AS company_id,
       company.name AS company_name
FROM (
         SELECT item.cargo_id, label.company_id AS company_id
         FROM shipping_list_items item
                  JOIN shipping_labels label ON label.id = item.shipping_label_id
         WHERE item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
         UNION
         SELECT item.cargo_id, label.shipping_company_id AS company_id
         FROM shipping_list_items item
                  JOIN shipping_labels label ON label.id = item.shipping_label_id
         WHERE item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
     ) related
         JOIN companies company ON company.id = related.company_id
ORDER BY related.cargo_id, company.name, company.id;

-- name: ListCargoContainersBatch :many
SELECT relation.cargo_id,
       container.id AS container_id,
       container.cin,
       size.id AS size_id,
       size.width_ft,
       size.length_ft,
       size.height_ft
FROM container_cargos relation
         JOIN containers container ON container.id = relation.container_id
         JOIN container_standardized_sizes size ON size.id = container.size_id
WHERE relation.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
ORDER BY relation.cargo_id, container.cin, container.id;

-- name: ListCargoShippingMovementItemsBatch :many
WITH movement_candidates AS (
    SELECT source.cargo_id AS requested_cargo_id,
           'onloading'::text AS movement_type,
           label.shipping_label_id AS movement_id,
           label.shipping_label_id,
           vessel.id AS vessel_id,
           vessel.name AS vessel_name,
           label.remarks,
           label.created_at,
           (SELECT COUNT(*)::bigint
            FROM onloading_list_items movement_item
                     JOIN onloading_list_item_images image
                          ON image.onloading_list_item_id = movement_item.id
            WHERE movement_item.onloading_label_id = label.shipping_label_id) AS evidence_count
    FROM onloading_list_items source
             JOIN onloading_labels label ON label.shipping_label_id = source.onloading_label_id
             JOIN vessels vessel ON vessel.id = label.vessel_id
    WHERE source.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
    UNION ALL
    SELECT source.cargo_id AS requested_cargo_id,
           'unloading'::text AS movement_type,
           label.shipping_label_id AS movement_id,
           label.shipping_label_id,
           vessel.id AS vessel_id,
           vessel.name AS vessel_name,
           label.remarks,
           label.created_at,
           (SELECT COUNT(*)::bigint
            FROM unloading_list_items movement_item
                     JOIN unloading_list_item_images image
                          ON image.unloading_list_item_id = movement_item.id
            WHERE movement_item.unloading_label_id = label.shipping_label_id) AS evidence_count
    FROM unloading_list_items source
             JOIN unloading_labels label ON label.shipping_label_id = source.unloading_label_id
             JOIN vessels vessel ON vessel.id = label.vessel_id
    WHERE source.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
), movement_items AS (
    SELECT 'onloading'::text AS movement_type,
           item.onloading_label_id AS movement_id,
           cargo.id AS cargo_id,
           cargo.name AS cargo_name
    FROM onloading_list_items item
             JOIN cargos cargo ON cargo.id = item.cargo_id
    UNION ALL
    SELECT 'unloading'::text AS movement_type,
           item.unloading_label_id AS movement_id,
           cargo.id AS cargo_id,
           cargo.name AS cargo_name
    FROM unloading_list_items item
             JOIN cargos cargo ON cargo.id = item.cargo_id
)
SELECT candidate.requested_cargo_id,
       candidate.movement_type,
       candidate.movement_id,
       candidate.shipping_label_id,
       candidate.vessel_id,
       candidate.vessel_name,
       candidate.remarks,
       candidate.created_at,
       candidate.evidence_count,
       item.cargo_id AS item_cargo_id,
       item.cargo_name AS item_cargo_name
FROM movement_candidates candidate
         JOIN movement_items item
              ON item.movement_type = candidate.movement_type
                  AND item.movement_id = candidate.movement_id
ORDER BY candidate.requested_cargo_id,
         candidate.created_at DESC,
         candidate.movement_id DESC,
         item.cargo_id;

-- name: ListShippingListRoutesBatch :many
SELECT route.shipping_label_id,
       route.order_no,
       address.id AS address_id,
       concat_ws(', ', NULLIF(address.unit_no, ''), address.address1, address.address2,
                 address.address3, address.city, address.state, address.postcode,
                 address.country_code) AS formatted_address,
       route.callsign
FROM shipping_routes route
         JOIN addresses address ON address.id = route.address_id
WHERE route.shipping_label_id = ANY (sqlc.arg(shipping_label_ids)::bigint[])
ORDER BY route.shipping_label_id, route.order_no;

-- name: ListShippingListCargoReferencesBatch :many
SELECT item.shipping_label_id,
       cargo.id AS cargo_id,
       cargo.name AS cargo_name
FROM shipping_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.shipping_label_id = ANY (sqlc.arg(shipping_label_ids)::bigint[])
ORDER BY item.shipping_label_id, item.id;

-- name: ListShippingMovementCargoReferencesBatch :many
SELECT 'onloading'::text AS movement_type,
       item.onloading_label_id AS movement_id,
       cargo.id AS cargo_id,
       cargo.name AS cargo_name
FROM onloading_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.onloading_label_id = ANY (sqlc.arg(movement_ids)::bigint[])
UNION ALL
SELECT 'unloading'::text AS movement_type,
       item.unloading_label_id AS movement_id,
       cargo.id AS cargo_id,
       cargo.name AS cargo_name
FROM unloading_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.unloading_label_id = ANY (sqlc.arg(movement_ids)::bigint[])
ORDER BY movement_type, movement_id, cargo_id;

-- name: CreateShippingRoutesBatch :exec
INSERT INTO shipping_routes (shipping_label_id, order_no, address_id, callsign)
SELECT sqlc.arg(shipping_label_id)::bigint,
       input.order_no,
       input.address_id,
       CASE WHEN input.callsign_present THEN input.callsign ELSE NULL END
FROM unnest(sqlc.arg(order_nos)::integer[]) WITH ORDINALITY orders(order_no, position)
         JOIN unnest(sqlc.arg(address_ids)::bigint[]) WITH ORDINALITY addresses(address_id, position)
              USING (position)
         JOIN unnest(sqlc.arg(callsigns)::text[]) WITH ORDINALITY callsigns(callsign, position)
              USING (position)
         JOIN unnest(sqlc.arg(callsign_present)::boolean[]) WITH ORDINALITY present(callsign_present, position)
              USING (position),
     LATERAL (SELECT orders.order_no, addresses.address_id, callsigns.callsign, present.callsign_present) input;

-- name: CreateShippingListItemsBatch :many
INSERT INTO shipping_list_items (shipping_label_id, cargo_id, remarks)
SELECT sqlc.arg(shipping_label_id)::bigint,
       input.cargo_id,
       CASE WHEN input.remarks_present THEN input.remarks ELSE NULL END
FROM unnest(sqlc.arg(cargo_ids)::bigint[]) WITH ORDINALITY cargos(cargo_id, position)
         JOIN unnest(sqlc.arg(remarks)::text[]) WITH ORDINALITY remarks(remarks, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks_present)::boolean[]) WITH ORDINALITY present(remarks_present, position)
              USING (position),
     LATERAL (SELECT cargos.cargo_id, remarks.remarks, present.remarks_present) input
RETURNING id, cargo_id;

-- name: LockShippingListItemsForManualIDs :exec
LOCK TABLE shipping_list_items IN SHARE ROW EXCLUSIVE MODE;

-- name: CreateShippingListItemsWithIDsBatch :many
INSERT INTO shipping_list_items (id, shipping_label_id, cargo_id, remarks)
SELECT ids.item_id, sqlc.arg(shipping_label_id)::bigint, cargos.cargo_id,
       CASE WHEN present.remarks_present THEN remarks.remarks ELSE NULL END
FROM unnest(sqlc.arg(item_ids)::bigint[]) WITH ORDINALITY ids(item_id, position)
         JOIN unnest(sqlc.arg(cargo_ids)::bigint[]) WITH ORDINALITY cargos(cargo_id, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks)::text[]) WITH ORDINALITY remarks(remarks, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks_present)::boolean[]) WITH ORDINALITY present(remarks_present, position)
              USING (position)
ON CONFLICT (id) DO NOTHING
RETURNING id, cargo_id;

-- name: AdvanceShippingListItemIDSequence :exec
SELECT setval(sequence_id, last_item_id)
FROM (SELECT pg_get_serial_sequence('shipping_list_items', 'id')::regclass AS sequence_id,
             (SELECT MAX(id) FROM shipping_list_items) AS last_item_id) state
WHERE sequence_id IS NOT NULL
  AND last_item_id > COALESCE(pg_sequence_last_value(sequence_id), 0);

-- name: UpsertShippingListItemImagesBatch :exec
INSERT INTO shipping_list_item_images (shipping_list_item_id, file_id, remarks)
SELECT input.item_id,
       input.file_id,
       CASE WHEN input.remarks_present THEN input.remarks ELSE NULL END
FROM unnest(sqlc.arg(item_ids)::bigint[]) WITH ORDINALITY items(item_id, position)
         JOIN unnest(sqlc.arg(file_ids)::bigint[]) WITH ORDINALITY files(file_id, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks)::text[]) WITH ORDINALITY remarks(remarks, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks_present)::boolean[]) WITH ORDINALITY present(remarks_present, position)
              USING (position),
     LATERAL (SELECT items.item_id, files.file_id, remarks.remarks, present.remarks_present) input
ON CONFLICT (shipping_list_item_id, file_id)
    DO UPDATE SET remarks = EXCLUDED.remarks;

-- name: CreateOnloadingMovementItemsBatch :many
INSERT INTO onloading_list_items (onloading_label_id, cargo_id, remarks)
SELECT sqlc.arg(shipping_label_id)::bigint,
       input.cargo_id,
       CASE WHEN input.remarks_present THEN input.remarks ELSE NULL END
FROM unnest(sqlc.arg(cargo_ids)::bigint[]) WITH ORDINALITY cargos(cargo_id, position)
         JOIN unnest(sqlc.arg(remarks)::text[]) WITH ORDINALITY remarks(remarks, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks_present)::boolean[]) WITH ORDINALITY present(remarks_present, position)
              USING (position),
     LATERAL (SELECT cargos.cargo_id, remarks.remarks, present.remarks_present) input
RETURNING id, cargo_id;

-- name: UpsertOnloadingMovementItemImagesBatch :exec
INSERT INTO onloading_list_item_images (onloading_list_item_id, file_id, remarks)
SELECT input.item_id,
       input.file_id,
       CASE WHEN input.remarks_present THEN input.remarks ELSE NULL END
FROM unnest(sqlc.arg(item_ids)::bigint[]) WITH ORDINALITY items(item_id, position)
         JOIN unnest(sqlc.arg(file_ids)::bigint[]) WITH ORDINALITY files(file_id, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks)::text[]) WITH ORDINALITY remarks(remarks, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks_present)::boolean[]) WITH ORDINALITY present(remarks_present, position)
              USING (position),
     LATERAL (SELECT items.item_id, files.file_id, remarks.remarks, present.remarks_present) input
ON CONFLICT (onloading_list_item_id, file_id)
    DO UPDATE SET remarks = EXCLUDED.remarks;

-- name: CreateUnloadingMovementItemsBatch :many
INSERT INTO unloading_list_items (unloading_label_id, cargo_id, remarks)
SELECT sqlc.arg(shipping_label_id)::bigint,
       input.cargo_id,
       CASE WHEN input.remarks_present THEN input.remarks ELSE NULL END
FROM unnest(sqlc.arg(cargo_ids)::bigint[]) WITH ORDINALITY cargos(cargo_id, position)
         JOIN unnest(sqlc.arg(remarks)::text[]) WITH ORDINALITY remarks(remarks, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks_present)::boolean[]) WITH ORDINALITY present(remarks_present, position)
              USING (position),
     LATERAL (SELECT cargos.cargo_id, remarks.remarks, present.remarks_present) input
RETURNING id, cargo_id;

-- name: UpsertUnloadingMovementItemImagesBatch :exec
INSERT INTO unloading_list_item_images (unloading_list_item_id, file_id, remarks)
SELECT input.item_id,
       input.file_id,
       CASE WHEN input.remarks_present THEN input.remarks ELSE NULL END
FROM unnest(sqlc.arg(item_ids)::bigint[]) WITH ORDINALITY items(item_id, position)
         JOIN unnest(sqlc.arg(file_ids)::bigint[]) WITH ORDINALITY files(file_id, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks)::text[]) WITH ORDINALITY remarks(remarks, position)
              USING (position)
         JOIN unnest(sqlc.arg(remarks_present)::boolean[]) WITH ORDINALITY present(remarks_present, position)
              USING (position),
     LATERAL (SELECT items.item_id, files.file_id, remarks.remarks, present.remarks_present) input
ON CONFLICT (unloading_list_item_id, file_id)
    DO UPDATE SET remarks = EXCLUDED.remarks;
