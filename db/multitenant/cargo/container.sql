CREATE TABLE containers
(
    id         bigserial PRIMARY KEY,
    cin        char(11)    NOT NULL, -- https://www.bic-code.org/identification-number/
    size_id    bigint      NOT NULL REFERENCES container_standardized_sizes (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TABLE container_standardized_sizes
(
    id        bigserial PRIMARY KEY,
    width_ft  integer NOT NULL,
    length_ft integer NOT NULL,
    height_ft integer NOT NULL
);

CREATE TABLE container_cargos
(
    container_id bigint NOT NULL REFERENCES containers (id),
    cargo_id     bigint NOT NULL REFERENCES cargos (id),
    PRIMARY KEY (container_id, cargo_id)
);

-- name: ContainerCargosExist :one
SELECT COUNT(*)::bigint = COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0)
FROM cargos
WHERE id = ANY (sqlc.arg(cargo_ids)::bigint[]);

-- name: ContainerSizeExists :one
SELECT EXISTS(
    SELECT 1
    FROM container_standardized_sizes
    WHERE id = sqlc.arg(id)
);

-- name: CountContainers :one
SELECT COUNT(*)::bigint
FROM containers container
         JOIN container_standardized_sizes size ON size.id = container.size_id
WHERE (COALESCE(cardinality(sqlc.arg(size_ids)::bigint[]), 0) = 0 OR
       container.size_id = ANY (sqlc.arg(size_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0) = 0 OR EXISTS(
    SELECT 1
    FROM container_cargos relation
    WHERE relation.container_id = container.id
      AND relation.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', container.id::text, container.cin,
                 size.width_ft::text, size.length_ft::text, size.height_ft::text)
           ILIKE '%' || sqlc.arg(search_query)::text || '%');

-- name: CreateContainer :one
INSERT INTO containers (cin, size_id)
VALUES (sqlc.arg(cin), sqlc.arg(size_id))
RETURNING id;

-- name: CreateContainerCargo :exec
INSERT INTO container_cargos (container_id, cargo_id)
VALUES (sqlc.arg(container_id), sqlc.arg(cargo_id));

-- name: DeleteContainerCargos :exec
DELETE
FROM container_cargos
WHERE container_id = sqlc.arg(container_id);

-- name: GetContainer :one
SELECT container.id,
       container.cin,
       size.id AS size_id,
       size.width_ft,
       size.length_ft,
       size.height_ft
FROM containers container
         JOIN container_standardized_sizes size ON size.id = container.size_id
WHERE container.id = sqlc.arg(id);

-- name: ListContainerCargoIDs :many
SELECT cargo_id
FROM container_cargos
WHERE container_id = sqlc.arg(container_id)
ORDER BY cargo_id;

-- name: ListContainerCargoReferences :many
SELECT cargo.id, cargo.name
FROM container_cargos relation
         JOIN cargos cargo ON cargo.id = relation.cargo_id
WHERE relation.container_id = sqlc.arg(container_id)
ORDER BY cargo.name, cargo.id;

-- name: ListContainerSizes :many
SELECT id, width_ft, length_ft, height_ft
FROM container_standardized_sizes
ORDER BY length_ft, width_ft, height_ft, id;

-- name: ListContainers :many
SELECT container.id,
       container.cin,
       size.id AS size_id,
       size.width_ft,
       size.length_ft,
       size.height_ft
FROM containers container
         JOIN container_standardized_sizes size ON size.id = container.size_id
WHERE (COALESCE(cardinality(sqlc.arg(size_ids)::bigint[]), 0) = 0 OR
       container.size_id = ANY (sqlc.arg(size_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(cargo_ids)::bigint[]), 0) = 0 OR EXISTS(
    SELECT 1
    FROM container_cargos relation
    WHERE relation.container_id = container.id
      AND relation.cargo_id = ANY (sqlc.arg(cargo_ids)::bigint[])
))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', container.id::text, container.cin,
                 size.width_ft::text, size.length_ft::text, size.height_ft::text)
           ILIKE '%' || sqlc.arg(search_query)::text || '%')
ORDER BY container.id DESC
LIMIT sqlc.arg(result_limit)::integer
    OFFSET sqlc.arg(result_offset)::bigint;

-- name: UpdateContainer :execrows
UPDATE containers
SET cin = CASE
              WHEN sqlc.arg(update_cin)::boolean THEN sqlc.arg(cin)::text
              ELSE cin
    END,
    size_id = CASE
                  WHEN sqlc.arg(update_size)::boolean THEN sqlc.arg(size_id)::bigint
                  ELSE size_id
        END
WHERE id = sqlc.arg(container_id);