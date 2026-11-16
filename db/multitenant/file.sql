CREATE TABLE files
(
    id          bigserial PRIMARY KEY,
    filename    text        NOT NULL,
    url         text        NOT NULL,
    size_kb     integer     NOT NULL,
    mimetype    text        NOT NULL,
    uploader_id bigint      NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at  timestamptz
);

-- name: GetFileById :one
SELECT *
FROM files
WHERE id = $1;

-- name: InsertFile :one
INSERT INTO files(filename, url, size_kb, mimetype, uploader_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;
