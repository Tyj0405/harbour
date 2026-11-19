CREATE TABLE onloading_labels
(
    shipping_label_id bigint      NOT NULL REFERENCES shipping_labels (id) PRIMARY KEY,
    vessel_id         bigint      NOT NULL REFERENCES vessels (id),
    remarks           text,
    created_at        timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at        timestamptz
);

CREATE TABLE onloading_list_items
(
    id                 bigserial PRIMARY KEY,
    onloading_label_id bigint NOT NULL REFERENCES onloading_labels (shipping_label_id),
    cargo_id           bigint NOT NULL REFERENCES cargos (id),
    remarks            text,
    UNIQUE (onloading_label_id, cargo_id)
);

CREATE TABLE onloading_list_item_images
(
    onloading_list_item_id bigint NOT NULL REFERENCES onloading_list_items (id),
    file_id                bigint NOT NULL REFERENCES files (id),
    remarks                text,
    PRIMARY KEY (onloading_list_item_id, file_id)
);

-- name: CreateOnloadingMovement :one
INSERT INTO onloading_labels (shipping_label_id, vessel_id, remarks, created_at)
VALUES (sqlc.arg(shipping_label_id), sqlc.arg(vessel_id), sqlc.narg(remarks), CURRENT_TIMESTAMP)
-- Lock/reuse the existing header without changing its vessel, remarks or time.
ON CONFLICT (shipping_label_id) DO UPDATE
SET shipping_label_id = EXCLUDED.shipping_label_id
RETURNING vessel_id, deleted_at;

-- name: RestartDeletedOnloadingMovement :exec
-- Called only after CreateOnloadingMovement has locked the deleted header.
-- Replace its deleted contents; retain the underlying uploaded files.
WITH removed_images AS (
    DELETE FROM onloading_list_item_images image
    USING onloading_list_items item, onloading_labels label
    WHERE image.onloading_list_item_id = item.id
      AND item.onloading_label_id = label.shipping_label_id
      AND label.shipping_label_id = sqlc.arg(shipping_label_id)
      AND label.deleted_at IS NOT NULL
    RETURNING image.onloading_list_item_id
), removed_items AS (
    DELETE FROM onloading_list_items item
    USING onloading_labels label
    WHERE item.onloading_label_id = label.shipping_label_id
      AND label.shipping_label_id = sqlc.arg(shipping_label_id)
      AND label.deleted_at IS NOT NULL
      AND (SELECT count(*) FROM removed_images) >= 0
    RETURNING item.id
)
UPDATE onloading_labels AS target
SET vessel_id = sqlc.arg(vessel_id),
    remarks = sqlc.narg(remarks),
    created_at = CURRENT_TIMESTAMP,
    deleted_at = NULL
WHERE target.shipping_label_id = sqlc.arg(shipping_label_id)
  AND target.deleted_at IS NOT NULL
  AND (SELECT count(*) FROM removed_items) >= 0;

-- name: DeleteOnloadingMovement :execrows
UPDATE onloading_labels
SET deleted_at = CURRENT_TIMESTAMP
WHERE shipping_label_id = sqlc.arg(shipping_label_id)
  AND deleted_at IS NULL;

-- name: DeleteOnloadingMovementItem :execrows
DELETE
FROM onloading_list_items
WHERE id = sqlc.arg(id);

-- name: DeleteOnloadingMovementItemImage :execrows
DELETE
FROM onloading_list_item_images
WHERE onloading_list_item_id = sqlc.arg(item_id)
  AND file_id = sqlc.arg(file_id);

-- name: DeleteOnloadingMovementItemImages :exec
DELETE
FROM onloading_list_item_images
WHERE onloading_list_item_id = sqlc.arg(onloading_list_item_id);

-- name: GetOnloadingMovement :one
SELECT label.shipping_label_id,
       label.vessel_id,
       vessel.name AS vessel_name,
       label.remarks,
       label.created_at
FROM onloading_labels label
         JOIN vessels vessel ON vessel.id = label.vessel_id
WHERE label.shipping_label_id = sqlc.arg(shipping_label_id)
  AND label.deleted_at IS NULL;

-- name: GetOnloadingMovementItemShippingListID :one
SELECT onloading_label_id
FROM onloading_list_items
WHERE id = sqlc.arg(id);

-- name: ListOnloadingMovementItemImages :many
SELECT item.id AS movement_item_id,
       file.id AS file_id,
       file.filename,
       file.url,
       file.mimetype,
       file.size_kb,
       image.remarks
FROM onloading_list_items item
         JOIN onloading_list_item_images image ON image.onloading_list_item_id = item.id
         JOIN files file ON file.id = image.file_id
WHERE item.onloading_label_id = sqlc.arg(onloading_label_id)
ORDER BY item.id, file.id;

-- name: ListOnloadingMovementItems :many
SELECT item.id,
       cargo.id AS cargo_id,
       cargo.name AS cargo_name,
       item.remarks
FROM onloading_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.onloading_label_id = sqlc.arg(onloading_label_id)
ORDER BY item.id;

-- name: UpdateOnloadingMovementInfo :execrows
UPDATE onloading_labels
SET vessel_id = CASE
                    WHEN sqlc.arg(update_vessel)::boolean THEN sqlc.arg(vessel_id)::bigint
                    ELSE vessel_id
    END,
    remarks = CASE
                  WHEN sqlc.arg(update_remarks)::boolean THEN sqlc.narg(remarks)::text
                  ELSE remarks
        END
WHERE shipping_label_id = sqlc.arg(shipping_label_id);

-- name: UpdateOnloadingMovementItem :execrows
UPDATE onloading_list_items
SET cargo_id = CASE
                   WHEN sqlc.arg(update_cargo)::boolean THEN sqlc.arg(cargo_id)::bigint
                   ELSE cargo_id
    END,
    remarks = CASE
                  WHEN sqlc.arg(update_remarks)::boolean THEN sqlc.narg(remarks)::text
                  ELSE remarks
        END
WHERE id = sqlc.arg(item_id);
