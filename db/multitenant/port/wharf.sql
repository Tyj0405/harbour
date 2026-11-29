CREATE TABLE wharfs
(
    id             bigserial PRIMARY KEY,
    name           text        NOT NULL,
    identification text        NOT NULL,
    area           geometry,
    terminal_id    bigint      NOT NULL REFERENCES terminals (id),
    created_at     timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at     timestamptz
);

-- name: CountWharf :one
SELECT COUNT(*)
FROM wharfs w
WHERE true
  AND w.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (w.name LIKE '%' || @query || '%' OR w.identification LIKE '%' || @query || '%') -- :if @query
  AND w.terminal_id = ANY (@terminal_ids::bigint[]) -- :if @terminal_ids
;

-- name: ListWharfs :many
SELECT *
FROM wharfs w
WHERE true
  AND w.deleted_at IS NULL                                                             -- :if @hide_soft_deleted
  AND (w.name LIKE '%' || @query || '%' OR w.identification LIKE '%' || @query || '%') -- :if @query
  AND w.terminal_id = ANY (@terminal_ids::bigint[])                                    -- :if @terminal_ids
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetWharfsByIds :many
SELECT *
FROM wharfs w
WHERE w.id = ANY (@wharf_ids::bigint[]);

-- name: InsertWharf :one
INSERT INTO wharfs(name, identification, area, terminal_id)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateWharf :exec
UPDATE wharfs
SET id             = id
  , name           = @name           -- :if @name
  , identification = @identification -- :if @identification
  , area           = @area           -- :if @area_do_update
WHERE id = $1
  AND deleted_at IS NULL;

-- name: SoftDeleteWharfsByIds :exec
UPDATE wharfs
SET deleted_at = current_timestamp
WHERE id = ANY (@wharf_ids::bigint[])
  AND deleted_at IS NULL;

