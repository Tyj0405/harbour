CREATE TABLE shipping_labels
(
    id                  bigserial PRIMARY KEY,
    port_id             bigint      NOT NULL REFERENCES ports (id),
    company_id          bigint      NOT NULL REFERENCES companies (id),
    shipping_company_id bigint      NOT NULL REFERENCES companies (id),
    remarks             text,
    created_at          timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at          timestamptz
);

CREATE TABLE shipping_routes
(
    shipping_label_id bigint  NOT NULL REFERENCES shipping_labels (id),
    order_no          integer NOT NULL,
    address_id        bigint  NOT NULL REFERENCES addresses (id),
    callsign          text,
    PRIMARY KEY (shipping_label_id, order_no)
);

CREATE TABLE shipping_list_items
(
    id                bigserial PRIMARY KEY,
    shipping_label_id bigint NOT NULL REFERENCES shipping_labels (id),
    cargo_id          bigint NOT NULL REFERENCES cargos (id),
    remarks           text,
    UNIQUE (shipping_label_id, cargo_id)
);

CREATE TABLE shipping_list_item_images
(
    shipping_list_item_id bigint NOT NULL REFERENCES shipping_list_items (id),
    file_id               bigint NOT NULL REFERENCES files (id),
    remarks               text,
    PRIMARY KEY (shipping_list_item_id, file_id)
);

-- name: CountShippingLists :one
SELECT COUNT(*)::bigint
FROM shipping_labels label
WHERE label.deleted_at IS NULL
  AND (COALESCE(cardinality(sqlc.arg(ids)::bigint[]), 0) = 0 OR
       label.id = ANY (sqlc.arg(ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       label.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(company_ids)::bigint[]), 0) = 0 OR
       label.company_id = ANY (sqlc.arg(company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(shipping_company_ids)::bigint[]), 0) = 0 OR
       label.shipping_company_id = ANY (sqlc.arg(shipping_company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0) = 0 OR EXISTS(
        SELECT 1
        FROM shipping_list_items item
        WHERE item.shipping_label_id = label.id
          AND item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
    ));

-- name: CountShippingMovements :one
WITH movements AS (
    SELECT 'onloading'::text AS movement_type,
           label.shipping_label_id AS movement_id,
           shipping.port_id,
           shipping.company_id,
           shipping.shipping_company_id,
           label.vessel_id
    FROM onloading_labels label
             JOIN shipping_labels shipping ON shipping.id = label.shipping_label_id
    WHERE label.deleted_at IS NULL
      AND shipping.deleted_at IS NULL
    UNION ALL
    SELECT 'unloading'::text AS movement_type,
           label.shipping_label_id AS movement_id,
           shipping.port_id,
           shipping.company_id,
           shipping.shipping_company_id,
           label.vessel_id
    FROM unloading_labels label
             JOIN shipping_labels shipping ON shipping.id = label.shipping_label_id
    WHERE label.deleted_at IS NULL
      AND shipping.deleted_at IS NULL
)
SELECT COUNT(*)::bigint
FROM movements movement
WHERE (COALESCE(cardinality(sqlc.arg(ids)::bigint[]), 0) = 0 OR
       movement.movement_id = ANY (sqlc.arg(ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       movement.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(company_ids)::bigint[]), 0) = 0 OR
       movement.company_id = ANY (sqlc.arg(company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(shipping_company_ids)::bigint[]), 0) = 0 OR
       movement.shipping_company_id = ANY (sqlc.arg(shipping_company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(vessel_ids)::bigint[]), 0) = 0 OR
       movement.vessel_id = ANY (sqlc.arg(vessel_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0) = 0 OR
       CASE movement.movement_type
           WHEN 'onloading' THEN EXISTS(
               SELECT 1
               FROM onloading_list_items item
               WHERE item.onloading_label_id = movement.movement_id
                 AND item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
           )
           ELSE EXISTS(
               SELECT 1
               FROM unloading_list_items item
               WHERE item.unloading_label_id = movement.movement_id
                 AND item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
           )
           END);

-- name: CreateShippingList :one
INSERT INTO shipping_labels (port_id, company_id, shipping_company_id, remarks, created_at)
VALUES (sqlc.arg(port_id), sqlc.arg(company_id), sqlc.arg(shipping_company_id), sqlc.narg(remarks), CURRENT_TIMESTAMP)
RETURNING id;

-- name: DeleteShippingList :execrows
UPDATE shipping_labels
SET deleted_at = CURRENT_TIMESTAMP
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: DeleteShippingListItem :execrows
DELETE
FROM shipping_list_items
WHERE id = sqlc.arg(id);

-- name: DeleteShippingListItemImage :execrows
DELETE
FROM shipping_list_item_images
WHERE shipping_list_item_id = sqlc.arg(item_id)
  AND file_id = sqlc.arg(file_id);

-- name: DeleteShippingListItemImages :exec
DELETE
FROM shipping_list_item_images
WHERE shipping_list_item_id = sqlc.arg(shipping_list_item_id);

-- name: GetShippingList :one
SELECT label.id,
       label.port_id,
       port.name AS port_name,
       label.company_id,
       company.name AS company_name,
       label.shipping_company_id,
       shipping_company.name AS shipping_company_name,
       label.remarks,
       label.created_at
FROM shipping_labels label
         JOIN ports port ON port.id = label.port_id
         JOIN companies company ON company.id = label.company_id
         JOIN companies shipping_company ON shipping_company.id = label.shipping_company_id
WHERE label.id = sqlc.arg(id)
  AND label.deleted_at IS NULL;

-- name: ListShippingListItemImages :many
SELECT item.id AS shipping_list_item_id,
       file.id AS file_id,
       file.filename,
       file.url,
       file.mimetype,
       file.size_kb,
       image.remarks
FROM shipping_list_items item
         JOIN shipping_list_item_images image ON image.shipping_list_item_id = item.id
         JOIN files file ON file.id = image.file_id
WHERE item.shipping_label_id = sqlc.arg(shipping_label_id)
ORDER BY item.id, file.id;

-- name: ListShippingListItems :many
SELECT item.id,
       cargo.id AS cargo_id,
       cargo.name AS cargo_name,
       item.remarks
FROM shipping_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.shipping_label_id = sqlc.arg(shipping_label_id)
ORDER BY item.id;

-- name: ListShippingLists :many
SELECT label.id,
       label.port_id,
       port.name AS port_name,
       label.company_id,
       company.name AS company_name,
       label.shipping_company_id,
       shipping_company.name AS shipping_company_name,
       label.remarks,
       label.created_at,
       (SELECT COUNT(*)::bigint
        FROM shipping_list_items item
                 JOIN shipping_list_item_images image ON image.shipping_list_item_id = item.id
        WHERE item.shipping_label_id = label.id) AS evidence_count
FROM shipping_labels label
         JOIN ports port ON port.id = label.port_id
         JOIN companies company ON company.id = label.company_id
         JOIN companies shipping_company ON shipping_company.id = label.shipping_company_id
WHERE label.deleted_at IS NULL
  AND (COALESCE(cardinality(sqlc.arg(ids)::bigint[]), 0) = 0 OR
       label.id = ANY (sqlc.arg(ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       label.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(company_ids)::bigint[]), 0) = 0 OR
       label.company_id = ANY (sqlc.arg(company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(shipping_company_ids)::bigint[]), 0) = 0 OR
       label.shipping_company_id = ANY (sqlc.arg(shipping_company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0) = 0 OR EXISTS(
        SELECT 1
        FROM shipping_list_items item
        WHERE item.shipping_label_id = label.id
          AND item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
    ))
ORDER BY label.created_at DESC, label.id DESC
LIMIT sqlc.arg(result_limit)::integer
OFFSET sqlc.arg(result_offset)::bigint;

-- name: ListShippingMovements :many
WITH movements AS (
    SELECT 'onloading'::text AS movement_type,
           label.shipping_label_id AS movement_id,
           label.shipping_label_id,
           shipping.port_id,
           shipping.company_id,
           shipping.shipping_company_id,
           label.vessel_id,
           vessel.name AS vessel_name,
           label.remarks,
           label.created_at,
           (SELECT COUNT(*)::bigint
            FROM onloading_list_items item
                     JOIN onloading_list_item_images image ON image.onloading_list_item_id = item.id
            WHERE item.onloading_label_id = label.shipping_label_id) AS evidence_count
    FROM onloading_labels label
             JOIN shipping_labels shipping ON shipping.id = label.shipping_label_id
             JOIN vessels vessel ON vessel.id = label.vessel_id
    WHERE label.deleted_at IS NULL
      AND shipping.deleted_at IS NULL
    UNION ALL
    SELECT 'unloading'::text AS movement_type,
           label.shipping_label_id AS movement_id,
           label.shipping_label_id,
           shipping.port_id,
           shipping.company_id,
           shipping.shipping_company_id,
           label.vessel_id,
           vessel.name AS vessel_name,
           label.remarks,
           label.created_at,
           (SELECT COUNT(*)::bigint
            FROM unloading_list_items item
                     JOIN unloading_list_item_images image ON image.unloading_list_item_id = item.id
            WHERE item.unloading_label_id = label.shipping_label_id) AS evidence_count
    FROM unloading_labels label
             JOIN shipping_labels shipping ON shipping.id = label.shipping_label_id
             JOIN vessels vessel ON vessel.id = label.vessel_id
    WHERE label.deleted_at IS NULL
      AND shipping.deleted_at IS NULL
)
SELECT movement_type,
       movement_id,
       shipping_label_id,
       vessel_id,
       vessel_name,
       remarks,
       created_at,
       evidence_count
FROM movements movement
WHERE (COALESCE(cardinality(sqlc.arg(ids)::bigint[]), 0) = 0 OR
       movement.movement_id = ANY (sqlc.arg(ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       movement.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(company_ids)::bigint[]), 0) = 0 OR
       movement.company_id = ANY (sqlc.arg(company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(shipping_company_ids)::bigint[]), 0) = 0 OR
       movement.shipping_company_id = ANY (sqlc.arg(shipping_company_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(vessel_ids)::bigint[]), 0) = 0 OR
       movement.vessel_id = ANY (sqlc.arg(vessel_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0) = 0 OR
       CASE movement.movement_type
           WHEN 'onloading' THEN EXISTS(
               SELECT 1
               FROM onloading_list_items item
               WHERE item.onloading_label_id = movement.movement_id
                 AND item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
           )
           ELSE EXISTS(
               SELECT 1
               FROM unloading_list_items item
               WHERE item.unloading_label_id = movement.movement_id
                 AND item.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
           )
           END)
ORDER BY movement.created_at DESC, movement.movement_id DESC, movement.movement_type
LIMIT sqlc.arg(result_limit)::integer
OFFSET sqlc.arg(result_offset)::bigint;

-- name: ShippingListContainsCargos :one
SELECT COUNT(*)::bigint = COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0)
FROM shipping_list_items
WHERE shipping_label_id = sqlc.arg(shipping_label_id)
  AND cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[]);

-- name: UpdateShippingListInfo :execrows
UPDATE shipping_labels
SET port_id = CASE
                  WHEN sqlc.arg(update_port)::boolean THEN sqlc.arg(port_id)::bigint
                  ELSE port_id
    END,
    company_id = CASE
                     WHEN sqlc.arg(update_company)::boolean THEN sqlc.arg(company_id)::bigint
                     ELSE company_id
        END,
    shipping_company_id = CASE
                              WHEN sqlc.arg(update_shipping_company)::boolean
                                  THEN sqlc.arg(shipping_company_id)::bigint
                              ELSE shipping_company_id
        END,
    remarks = CASE
                  WHEN sqlc.arg(update_remarks)::boolean THEN sqlc.narg(remarks)::text
                  ELSE remarks
        END
WHERE id = sqlc.arg(shipping_label_id);

-- name: UpdateShippingListItem :execrows
UPDATE shipping_list_items
SET cargo_id = CASE
                   WHEN sqlc.arg(update_cargo)::boolean THEN sqlc.arg(cargo_id)::bigint
                   ELSE cargo_id
    END,
    remarks = CASE
                  WHEN sqlc.arg(update_remarks)::boolean THEN sqlc.narg(remarks)::text
                  ELSE remarks
        END
WHERE id = sqlc.arg(item_id);

-- name: ListShippingMovementVessels :many
SELECT id, name
FROM vessels
WHERE deleted_at IS NULL
ORDER BY name, id;

