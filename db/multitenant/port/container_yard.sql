CREATE TABLE container_yards
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    area       geometry,
    wharf_id   bigint      NOT NULL REFERENCES wharfs (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TABLE container_yard_containers
(
    container_yard_id bigint      NOT NULL REFERENCES container_yards (id),
    container_id      bigint      NOT NULL REFERENCES containers (id),
    entered_at        timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (container_yard_id, container_id)
);

-- name: CountContainerYard :one
SELECT COUNT(*)
FROM container_yards ca
WHERE true
  AND ca.deleted_at IS NULL               -- :if @hide_soft_deleted
  AND (ca.name LIKE '%' || @query || '%') -- :if @query
  AND ca.wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
;

-- name: ListContainerYards :many
SELECT *
FROM container_yards ca
WHERE true
  AND ca.deleted_at IS NULL                    -- :if @hide_soft_deleted
  AND (ca.name LIKE '%' || @query || '%')      -- :if @query
  AND ca.wharf_id = ANY (@wharf_ids::bigint[]) -- :if @wharf_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetContainerYardsByIds :many
SELECT *
FROM container_yards ca
WHERE ca.id = ANY (@container_yard_ids::bigint[]);

-- name: InsertContainerYard :one
INSERT INTO container_yards(name, area, wharf_id)
VALUES ($1, $2, $3)
RETURNING id;

-- name: UpdateContainerYard :exec
UPDATE container_yards
SET id   = id
  , name = @name -- :if @name
  , area = @area -- :if @area_do_update
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteContainerYardsByIds :exec
UPDATE container_yards
SET deleted_at = current_timestamp
WHERE id = ANY (@container_yard_ids::bigint[])
  AND deleted_at IS NULL;

-- name: ListContainerYardContainers :many
SELECT cyc.*, sqlc.embed(c), sqlc.embed(css)
FROM container_yard_containers cyc
         JOIN containers c ON cyc.container_id = c.id
         JOIN container_standardized_sizes css ON css.id = c.size_id
WHERE true
  AND c.deleted_at IS NULL                                        -- :if @hide_soft_deleted
  AND cyc.container_yard_id = ANY (@container_yard_ids::bigint[]) -- :if @container_yard_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');
