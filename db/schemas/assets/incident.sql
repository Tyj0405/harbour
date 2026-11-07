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
    created_at  timestamptz     NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE incident_log_images
(
    incident_log_id bigint NOT NULL REFERENCES incident_logs (id),
    file_id         bigint NOT NULL REFERENCES files (id),
    remarks         text,
    PRIMARY KEY (incident_log_id, file_id)
);

-- name: ListIncidents :many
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
       i.created_at,
       latest.status AS latest_status,
       (
           SELECT count(*)
           FROM incident_logs AS evidence_logs
                    JOIN incident_log_images AS images
                         ON images.incident_log_id = evidence_logs.id
           WHERE evidence_logs.incident_id = i.id
       ) AS evidence_count
FROM incidents AS i
         JOIN ports AS p ON p.id = i.port_id
         JOIN users AS u ON u.id = i.created_by
         LEFT JOIN berths AS b ON b.id = i.berth_id
         LEFT JOIN wharfs AS w ON w.id = i.wharf_id
         LEFT JOIN terminals AS t ON t.id = i.terminal_id
         JOIN LATERAL (
             SELECT logs.status
             FROM incident_logs AS logs
             WHERE logs.incident_id = i.id
             ORDER BY logs.created_at DESC, logs.id DESC
             LIMIT 1
         ) AS latest ON TRUE
WHERE i.port_id = sqlc.arg(port_id)
  AND (NOT sqlc.arg(filter_status)::boolean
    OR latest.status = sqlc.arg(latest_status)::incident_status)
  AND (sqlc.arg(search_query)::text = ''
    OR i.description ILIKE '%' || sqlc.arg(search_query)::text || '%'
    OR p.name ILIKE '%' || sqlc.arg(search_query)::text || '%'
    OR COALESCE(b.name, '') ILIKE '%' || sqlc.arg(search_query)::text || '%'
    OR COALESCE(w.name, '') ILIKE '%' || sqlc.arg(search_query)::text || '%'
    OR COALESCE(t.name, '') ILIKE '%' || sqlc.arg(search_query)::text || '%'
    OR u.username ILIKE '%' || sqlc.arg(search_query)::text || '%')
  AND (sqlc.arg(created_by_user_id)::bigint = 0
    OR i.created_by = sqlc.arg(created_by_user_id)::bigint)
  AND (sqlc.arg(before_id)::bigint = 0
    OR i.id < sqlc.arg(before_id)::bigint)
ORDER BY i.id DESC
LIMIT sqlc.arg(result_limit);

-- name: GetIncident :one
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
       i.created_at,
       latest.status AS latest_status,
       (
           SELECT count(*)
           FROM incident_logs AS evidence_logs
                    JOIN incident_log_images AS images
                         ON images.incident_log_id = evidence_logs.id
           WHERE evidence_logs.incident_id = i.id
       ) AS evidence_count
FROM incidents AS i
         JOIN ports AS p ON p.id = i.port_id
         JOIN users AS u ON u.id = i.created_by
         LEFT JOIN berths AS b ON b.id = i.berth_id
         LEFT JOIN wharfs AS w ON w.id = i.wharf_id
         LEFT JOIN terminals AS t ON t.id = i.terminal_id
         JOIN LATERAL (
             SELECT logs.status
             FROM incident_logs AS logs
             WHERE logs.incident_id = i.id
             ORDER BY logs.created_at DESC, logs.id DESC
             LIMIT 1
         ) AS latest ON TRUE
WHERE i.id = sqlc.arg(incident_id);

-- name: ListIncidentLogs :many
SELECT id,
       status,
       description,
       remarks,
       created_at
FROM incident_logs
WHERE incident_id = sqlc.arg(incident_id)
ORDER BY created_at DESC, id DESC;

-- name: ListIncidentLogImages :many
SELECT images.incident_log_id,
       files.id AS file_id,
       files.filename,
       files.url,
       files.mimetype,
       files.size_kb,
       images.remarks
FROM incident_log_images AS images
         JOIN incident_logs AS logs ON logs.id = images.incident_log_id
         JOIN files ON files.id = images.file_id
WHERE logs.incident_id = sqlc.arg(incident_id)
ORDER BY logs.created_at DESC, logs.id DESC, files.id;

-- name: IncidentLocationBelongsToPort :one
SELECT EXISTS (
           SELECT 1
           FROM ports AS port
           WHERE port.id = sqlc.arg(port_id)
       )
       AND CASE
               WHEN sqlc.narg(berth_id)::bigint IS NOT NULL THEN EXISTS (
                   SELECT 1
                   FROM berths AS berth
                            JOIN wharfs AS wharf ON wharf.id = berth.wharf_id
                            JOIN terminals AS terminal ON terminal.id = wharf.terminal_id
                   WHERE berth.id = sqlc.narg(berth_id)::bigint
                     AND terminal.port_id = sqlc.arg(port_id)
               )
               WHEN sqlc.narg(wharf_id)::bigint IS NOT NULL THEN EXISTS (
                   SELECT 1
                   FROM wharfs AS wharf
                            JOIN terminals AS terminal ON terminal.id = wharf.terminal_id
                   WHERE wharf.id = sqlc.narg(wharf_id)::bigint
                     AND terminal.port_id = sqlc.arg(port_id)
               )
               WHEN sqlc.narg(terminal_id)::bigint IS NOT NULL THEN EXISTS (
                   SELECT 1
                   FROM terminals AS terminal
                   WHERE terminal.id = sqlc.narg(terminal_id)::bigint
                     AND terminal.port_id = sqlc.arg(port_id)
               )
               ELSE TRUE
           END AS belongs_to_port;

-- name: FileExists :one
SELECT EXISTS (
    SELECT 1
    FROM files
    WHERE id = sqlc.arg(file_id)
);

-- name: CreateIncident :one
INSERT INTO incidents (description,
                       berth_id,
                       wharf_id,
                       terminal_id,
                       port_id,
                       created_by)
VALUES (sqlc.arg(description),
        sqlc.narg(berth_id),
        sqlc.narg(wharf_id),
        sqlc.narg(terminal_id),
        sqlc.arg(port_id),
        sqlc.arg(created_by))
RETURNING id, description, berth_id, wharf_id, terminal_id, port_id, created_by, created_at;

-- name: CreateIncidentLog :one
INSERT INTO incident_logs (incident_id, status, description, remarks)
VALUES (sqlc.arg(incident_id),
        sqlc.arg(status),
        sqlc.arg(description),
        sqlc.narg(remarks))
RETURNING id, incident_id, status, description, remarks, created_at;

-- name: CreateIncidentLogImage :exec
INSERT INTO incident_log_images (incident_log_id, file_id, remarks)
VALUES (sqlc.arg(incident_log_id),
        sqlc.arg(file_id),
        sqlc.narg(remarks));
