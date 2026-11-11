CREATE TYPE incident_status AS ENUM ('open', 'investigating', 'resolving', 'resolved', 'not_planned');

CREATE TABLE incidents
(
    id          bigserial PRIMARY KEY,
    description text        NOT NULL,
    berth_id    bigint REFERENCES berths (id),
    wharf_id    bigint REFERENCES wharfs (id),
    terminal_id bigint REFERENCES terminals (id),
    port_id     bigint      NOT NULL REFERENCES ports (id),
    created_by  bigint      NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE incident_logs
(
    id          bigserial PRIMARY KEY,
    incident_id bigint          NOT NULL REFERENCES incidents (id),
    status      incident_status NOT NULL,
    description text            NOT NULL,
    remarks     text,
    created_by  bigint          NOT NULL REFERENCES users (id),
    created_at  timestamptz     NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE incident_log_images
(
    incident_log_id bigint NOT NULL REFERENCES incident_logs (id),
    file_id         bigint NOT NULL REFERENCES files (id),
    remarks         text,
    PRIMARY KEY (incident_log_id, file_id)
);


-- name: GetIncidentSummary :one
SELECT i.id,
       i.description,
       i.port_id,
       p.name AS port_name,
       i.berth_id,
       b.name AS berth_name,
       i.wharf_id,
       w.name AS wharf_name,
       i.terminal_id,
       t.name AS terminal_name,
       i.created_by,
       u.username AS created_by_username,
       i.created_at
FROM incidents i
         JOIN ports p ON p.id = i.port_id
         JOIN users u ON u.id = i.created_by
         LEFT JOIN berths b ON b.id = i.berth_id
         LEFT JOIN wharfs w ON w.id = i.wharf_id
         LEFT JOIN terminals t ON t.id = i.terminal_id
WHERE i.id = $1;

-- name: GetIncidentLog :many
SELECT sqlc.embed(il),sqlc.embed(ili),sqlc.embed(f)
FROM incident_logs  il
    join incident_log_images ili on il.id = ili.incident_log_id
    join files f on ili.file_id = f.id
    where  il.incident_id=$1;

-- name: ListIncidentLogs :many
SELECT il.id,
       il.incident_id,
       il.status,
       il.description,
       il.remarks,
       il.created_by,
       u.username AS created_by_username,
       il.created_at
FROM incident_logs il
         JOIN users u ON u.id = il.created_by
WHERE il.incident_id = $1
ORDER BY il.created_at DESC, il.id DESC;

-- name: ListIncidentLogImages :many
SELECT ili.incident_log_id,
       f.id AS file_id,
       f.filename,
       f.url,
       f.mimetype,
       f.size_kb,
       ili.remarks
FROM incident_log_images ili
         JOIN incident_logs il ON il.id = ili.incident_log_id
         JOIN files f ON f.id = ili.file_id
WHERE il.incident_id = $1
ORDER BY ili.incident_log_id DESC, f.id;





