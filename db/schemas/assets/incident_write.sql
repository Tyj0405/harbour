-- Incident validation and write queries.
--
-- Transactions are controlled by internal/incident/services/write.go. Keeping
-- the statements small makes each validation and write step easy to test.

-- ==========================================================================
-- Validation
-- ==========================================================================

-- Verify that the selected location belongs to the selected Port.
-- When no specific location is supplied, only the Port needs to exist.
-- name: IncidentLocationBelongsToPort :one
SELECT CASE
           WHEN sqlc.narg(berth_id)::bigint IS NOT NULL THEN EXISTS (
               SELECT 1
               FROM berths AS berth
                        JOIN wharfs AS wharf
                             ON wharf.id = berth.wharf_id
                        JOIN terminals AS terminal
                             ON terminal.id = wharf.terminal_id
               WHERE berth.id = sqlc.narg(berth_id)::bigint
                 AND terminal.port_id = sqlc.arg(port_id)
           )
           WHEN sqlc.narg(wharf_id)::bigint IS NOT NULL THEN EXISTS (
               SELECT 1
               FROM wharfs AS wharf
                        JOIN terminals AS terminal
                             ON terminal.id = wharf.terminal_id
               WHERE wharf.id = sqlc.narg(wharf_id)::bigint
                 AND terminal.port_id = sqlc.arg(port_id)
           )
           WHEN sqlc.narg(terminal_id)::bigint IS NOT NULL THEN EXISTS (
               SELECT 1
               FROM terminals AS terminal
               WHERE terminal.id = sqlc.narg(terminal_id)::bigint
                 AND terminal.port_id = sqlc.arg(port_id)
           )
           ELSE EXISTS (
               SELECT 1
               FROM ports AS port
               WHERE port.id = sqlc.arg(port_id)
           )
           END AS belongs_to_port;


-- An image can only be attached after its File record has been uploaded.
-- name: FileExists :one
SELECT EXISTS (
    SELECT 1
    FROM files AS file
    WHERE file.id = sqlc.arg(file_id)
);


-- ==========================================================================
-- Writes
-- ==========================================================================

-- name: CreateIncident :one
INSERT INTO incidents (
    description,
    berth_id,
    wharf_id,
    terminal_id,
    port_id,
    created_by
)
VALUES (
    sqlc.arg(description),
    sqlc.narg(berth_id),
    sqlc.narg(wharf_id),
    sqlc.narg(terminal_id),
    sqlc.arg(port_id),
    sqlc.arg(created_by)
)
RETURNING id,
          description,
          berth_id,
          wharf_id,
          terminal_id,
          port_id,
          created_by,
          created_at;


-- Used for both the initial OPEN log and later status updates.
-- name: CreateIncidentLog :one
INSERT INTO incident_logs (
    incident_id,
    status,
    description,
    remarks
)
VALUES (
    sqlc.arg(incident_id),
    sqlc.arg(status),
    sqlc.arg(description),
    sqlc.narg(remarks)
)
RETURNING id,
          incident_id,
          status,
          description,
          remarks,
          created_at;


-- Link an already-uploaded File to one Incident log entry.
-- name: CreateIncidentLogImage :exec
INSERT INTO incident_log_images (
    incident_log_id,
    file_id,
    remarks
)
VALUES (
    sqlc.arg(incident_log_id),
    sqlc.arg(file_id),
    sqlc.narg(remarks)
);
