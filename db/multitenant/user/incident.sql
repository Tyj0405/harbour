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
    created_at  timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at  timestamptz
);

CREATE TABLE incident_logs
(
    id          bigserial PRIMARY KEY,
    incident_id bigint          NOT NULL REFERENCES incidents (id),
    status      incident_status NOT NULL,
    description text            NOT NULL,
    remarks     text,
    created_by  bigint          NOT NULL REFERENCES users (id),
    created_at  timestamptz     NOT NULL DEFAULT current_timestamp
);

CREATE TABLE incident_log_images
(
    incident_log_id bigint NOT NULL REFERENCES incident_logs (id),
    file_id         bigint NOT NULL REFERENCES files (id),
    remarks         text,
    PRIMARY KEY (incident_log_id, file_id)
);

-- name: GetIncidentById :one
SELECT *
FROM incidents
WHERE id = $1 AND deleted_at IS NULL;

-- Total records for offset pagination. The latest status is derived from the newest log.
-- name: CountIncidents :one
SELECT COUNT(*)::bigint
FROM incidents i
         JOIN ports p ON p.id = i.port_id
         JOIN users u ON u.id = i.created_by
         LEFT JOIN berths b ON b.id = i.berth_id
         LEFT JOIN wharfs w ON w.id = i.wharf_id
         LEFT JOIN terminals t ON t.id = i.terminal_id
         JOIN LATERAL (
    SELECT il.status
    FROM incident_logs il
    WHERE il.incident_id = i.id
    ORDER BY il.created_at DESC, il.id DESC
    LIMIT 1
    ) latest_log ON TRUE
WHERE i.deleted_at IS NULL
  AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       i.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(latest_statuses)::incident_status[]), 0) = 0 OR
       latest_log.status = ANY (sqlc.arg(latest_statuses)::incident_status[]))
  AND (COALESCE(cardinality(sqlc.arg(created_by_user_ids)::bigint[]), 0) = 0 OR
       i.created_by = ANY (sqlc.arg(created_by_user_ids)::bigint[]))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', i.description, p.name, b.name, w.name, t.name, u.username)
           ILIKE '%' || sqlc.arg(search_query)::text || '%');

-- Incident list data. The latest status is derived from the newest log.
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
       latest_log.status AS latest_status,
       COUNT(ili.file_id)::bigint AS evidence_count
FROM incidents i
         JOIN ports p ON p.id = i.port_id
         JOIN users u ON u.id = i.created_by
         LEFT JOIN berths b ON b.id = i.berth_id
         LEFT JOIN wharfs w ON w.id = i.wharf_id
         LEFT JOIN terminals t ON t.id = i.terminal_id
         JOIN LATERAL (
    SELECT il.status
    FROM incident_logs il
    WHERE il.incident_id = i.id
    ORDER BY il.created_at DESC, il.id DESC
    LIMIT 1
    ) latest_log ON TRUE
         LEFT JOIN incident_logs all_logs ON all_logs.incident_id = i.id
         LEFT JOIN incident_log_images ili ON ili.incident_log_id = all_logs.id
WHERE i.deleted_at IS NULL
  AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       i.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(latest_statuses)::incident_status[]), 0) = 0 OR
       latest_log.status = ANY (sqlc.arg(latest_statuses)::incident_status[]))
  AND (COALESCE(cardinality(sqlc.arg(created_by_user_ids)::bigint[]), 0) = 0 OR
       i.created_by = ANY (sqlc.arg(created_by_user_ids)::bigint[]))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', i.description, p.name, b.name, w.name, t.name, u.username)
           ILIKE '%' || sqlc.arg(search_query)::text || '%')
GROUP BY i.id,
         p.name,
         b.name,
         w.name,
         t.name,
         u.username,
         latest_log.status
ORDER BY i.id DESC
LIMIT sqlc.arg(result_limit)::integer
OFFSET sqlc.arg(result_offset)::bigint;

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
WHERE i.id = $1 AND i.deleted_at IS NULL;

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

-- name: IncidentLocationBelongsToPort :one
WITH requested_location AS (
    SELECT sqlc.arg(port_id)::bigint     AS port_id,
           sqlc.narg(berth_id)::bigint   AS berth_id,
           sqlc.narg(wharf_id)::bigint   AS wharf_id,
           sqlc.narg(terminal_id)::bigint AS terminal_id
)
SELECT (CASE
           WHEN r.berth_id IS NOT NULL THEN EXISTS(
               SELECT 1
               FROM berths b
                        JOIN wharfs w ON w.id = b.wharf_id
                        JOIN terminals t ON t.id = w.terminal_id
               WHERE b.id = r.berth_id
                 AND t.port_id = r.port_id
           )
           WHEN r.wharf_id IS NOT NULL THEN EXISTS(
               SELECT 1
               FROM wharfs w
                        JOIN terminals t ON t.id = w.terminal_id
               WHERE w.id = r.wharf_id
                 AND t.port_id = r.port_id
           )
           WHEN r.terminal_id IS NOT NULL THEN EXISTS(
               SELECT 1
               FROM terminals t
               WHERE t.id = r.terminal_id
                 AND t.port_id = r.port_id
           )
           ELSE EXISTS(
               SELECT 1
               FROM ports p
               WHERE p.id = r.port_id
           )
           END)::boolean AS belongs_to_port
FROM requested_location r;

-- name: FileExists :one
SELECT EXISTS(
    SELECT 1
    FROM files
    WHERE id = $1
) AS file_exists;

-- name: CreateIncident :one
INSERT INTO incidents (description, berth_id, wharf_id, terminal_id, port_id, created_by)
VALUES (sqlc.arg(description),
        sqlc.narg(berth_id),
        sqlc.narg(wharf_id),
        sqlc.narg(terminal_id),
        sqlc.arg(port_id),
        sqlc.arg(created_by))
RETURNING id;

-- name: CreateIncidentLog :one
INSERT INTO incident_logs (incident_id, status, description, remarks, created_by)
VALUES (sqlc.arg(incident_id),
        sqlc.arg(status),
        sqlc.arg(description),
        sqlc.narg(remarks),
        sqlc.arg(created_by))
RETURNING id;

-- name: CreateIncidentLogImage :exec
INSERT INTO incident_log_images (incident_log_id, file_id, remarks)
VALUES (sqlc.arg(incident_log_id), sqlc.arg(file_id), sqlc.narg(remarks));

-- Locks and returns the current location fields used to validate and serialize
-- concurrent incident updates.
-- name: GetIncidentForUpdate :one
SELECT id,
       created_by,
       port_id,
       berth_id,
       wharf_id,
       terminal_id
FROM incidents
WHERE id = sqlc.arg(incident_id) AND deleted_at IS NULL
FOR UPDATE;

-- Updates the incident's editable summary and location fields. The service
-- supplies the effective location, including unchanged values.
-- name: UpdateIncident :execrows
UPDATE incidents
SET description = CASE
                      WHEN sqlc.arg(update_description)::boolean
                          THEN sqlc.arg(description)::text
                      ELSE description
    END,
    port_id = sqlc.arg(port_id)::bigint,
    berth_id = sqlc.narg(berth_id)::bigint,
    wharf_id = sqlc.narg(wharf_id)::bigint,
    terminal_id = sqlc.narg(terminal_id)::bigint
WHERE id = sqlc.arg(incident_id)::bigint AND deleted_at IS NULL;

-- name: DeleteIncident :execrows
UPDATE incidents SET deleted_at = current_timestamp
WHERE id = $1 AND deleted_at IS NULL;

-- Serialize log edits/removals on the parent incident, including last-log checks.
-- name: GetIncidentLogForUpdate :one
SELECT il.incident_id
FROM incident_logs il JOIN incidents i ON i.id = il.incident_id
WHERE il.id = $1 AND i.deleted_at IS NULL
FOR UPDATE OF i, il;

-- name: CountIncidentLogs :one
SELECT count(*) FROM incident_logs WHERE incident_id = $1;

-- name: UpdateIncidentLog :exec
UPDATE incident_logs
SET status = CASE WHEN sqlc.arg(update_status)::boolean THEN sqlc.arg(status)::incident_status ELSE status END,
    description = COALESCE(sqlc.narg(description)::text, description),
    remarks = CASE WHEN sqlc.arg(update_remarks)::boolean THEN NULLIF(sqlc.arg(remarks)::text, '') ELSE remarks END
WHERE id = sqlc.arg(log_id);

-- name: RemoveIncidentLogImages :exec
DELETE FROM incident_log_images WHERE incident_log_id = $1;

-- name: RemoveIncidentLog :exec
DELETE FROM incident_logs WHERE id = $1;

-- name: CreateIncidentLogImages :exec
INSERT INTO incident_log_images (incident_log_id, file_id, remarks)
SELECT sqlc.arg(log_id)::bigint, image.file_id, image.remarks
FROM jsonb_to_recordset(sqlc.arg(images)::jsonb) AS image(file_id bigint, remarks text);
