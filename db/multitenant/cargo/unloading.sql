CREATE TABLE unloading_labels
(
    shipping_label_id bigint      NOT NULL REFERENCES shipping_labels (id) PRIMARY KEY,
    vessel_id         bigint      NOT NULL REFERENCES vessels (id),
    remarks           text,
    created_at        timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at        timestamptz
);

CREATE TABLE unloading_list_items
(
    id                 bigserial PRIMARY KEY,
    unloading_label_id bigint NOT NULL REFERENCES unloading_labels (shipping_label_id),
    cargo_id           bigint NOT NULL REFERENCES cargos (id),
    remarks            text,
    UNIQUE (unloading_label_id, cargo_id)
);

CREATE TABLE unloading_list_item_images
(
    unloading_list_item_id bigint NOT NULL REFERENCES unloading_list_items (id),
    file_id                bigint NOT NULL REFERENCES files (id),
    remarks                text,
    PRIMARY KEY (unloading_list_item_id, file_id)
);

-- name: CreateUnloadingMovement :one
INSERT INTO unloading_labels (shipping_label_id, vessel_id, remarks, created_at)
VALUES (sqlc.arg(shipping_label_id), sqlc.arg(vessel_id), sqlc.narg(remarks), CURRENT_TIMESTAMP)
-- Lock/reuse the existing header without changing its vessel, remarks or time.
ON CONFLICT (shipping_label_id) DO UPDATE
SET shipping_label_id = EXCLUDED.shipping_label_id
RETURNING vessel_id, deleted_at;

-- name: RestartDeletedUnloadingMovement :exec
-- Called only after CreateUnloadingMovement has locked the deleted header.
-- Replace its deleted contents; retain the underlying uploaded files.
WITH removed_images AS (
    DELETE FROM unloading_list_item_images image
    USING unloading_list_items item, unloading_labels label
    WHERE image.unloading_list_item_id = item.id
      AND item.unloading_label_id = label.shipping_label_id
      AND label.shipping_label_id = sqlc.arg(shipping_label_id)
      AND label.deleted_at IS NOT NULL
    RETURNING image.unloading_list_item_id
), removed_items AS (
    DELETE FROM unloading_list_items item
    USING unloading_labels label
    WHERE item.unloading_label_id = label.shipping_label_id
      AND label.shipping_label_id = sqlc.arg(shipping_label_id)
      AND label.deleted_at IS NOT NULL
      AND (SELECT count(*) FROM removed_images) >= 0
    RETURNING item.id
)
UPDATE unloading_labels AS target
SET vessel_id = sqlc.arg(vessel_id),
    remarks = sqlc.narg(remarks),
    created_at = CURRENT_TIMESTAMP,
    deleted_at = NULL
WHERE target.shipping_label_id = sqlc.arg(shipping_label_id)
  AND target.deleted_at IS NOT NULL
  AND (SELECT count(*) FROM removed_items) >= 0;

-- name: DeleteUnloadingMovement :execrows
UPDATE unloading_labels
SET deleted_at = CURRENT_TIMESTAMP
WHERE shipping_label_id = sqlc.arg(shipping_label_id)
  AND deleted_at IS NULL;

-- name: DeleteUnloadingMovementItem :execrows
DELETE
FROM unloading_list_items
WHERE id = sqlc.arg(id);

-- name: DeleteUnloadingMovementItemImage :execrows
DELETE
FROM unloading_list_item_images
WHERE unloading_list_item_id = sqlc.arg(item_id)
  AND file_id = sqlc.arg(file_id);

-- name: DeleteUnloadingMovementItemImages :exec
DELETE
FROM unloading_list_item_images
WHERE unloading_list_item_id = sqlc.arg(unloading_list_item_id);

-- name: GetUnloadingMovement :one
SELECT label.shipping_label_id,
       label.vessel_id,
       vessel.name AS vessel_name,
       label.remarks,
       label.created_at
FROM unloading_labels label
         JOIN vessels vessel ON vessel.id = label.vessel_id
WHERE label.shipping_label_id = sqlc.arg(shipping_label_id)
  AND label.deleted_at IS NULL;

-- name: GetUnloadingMovementItemShippingListID :one
SELECT unloading_label_id
FROM unloading_list_items
WHERE id = sqlc.arg(id);

-- name: ListUnloadingMovementItemImages :many
SELECT item.id AS movement_item_id,
       file.id AS file_id,
       file.filename,
       file.url,
       file.mimetype,
       file.size_kb,
       image.remarks
FROM unloading_list_items item
         JOIN unloading_list_item_images image ON image.unloading_list_item_id = item.id
         JOIN files file ON file.id = image.file_id
WHERE item.unloading_label_id = sqlc.arg(unloading_label_id)
ORDER BY item.id, file.id;

-- name: ListUnloadingMovementItems :many
SELECT item.id,
       cargo.id AS cargo_id,
       cargo.name AS cargo_name,
       item.remarks
FROM unloading_list_items item
         JOIN cargos cargo ON cargo.id = item.cargo_id
WHERE item.unloading_label_id = sqlc.arg(unloading_label_id)
ORDER BY item.id;

-- name: UpdateUnloadingMovementInfo :execrows
UPDATE unloading_labels
SET vessel_id = CASE
                    WHEN sqlc.arg(update_vessel)::boolean THEN sqlc.arg(vessel_id)::bigint
                    ELSE vessel_id
    END,
    remarks = CASE
                  WHEN sqlc.arg(update_remarks)::boolean THEN sqlc.narg(remarks)::text
                  ELSE remarks
        END
WHERE shipping_label_id = sqlc.arg(shipping_label_id);

-- name: UpdateUnloadingMovementItem :execrows
UPDATE unloading_list_items
SET cargo_id = CASE
                   WHEN sqlc.arg(update_cargo)::boolean THEN sqlc.arg(cargo_id)::bigint
                   ELSE cargo_id
    END,
    remarks = CASE
                  WHEN sqlc.arg(update_remarks)::boolean THEN sqlc.narg(remarks)::text
                  ELSE remarks
        END
WHERE id = sqlc.arg(item_id);

