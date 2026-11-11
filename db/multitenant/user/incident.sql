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
SELECT sqlc.embed(i),
       sqlc.embed(b),sqlc.embed(w),
       sqlc.embed(t),sqlc.embed(p),
       sqlc.embed(u)
FROM incidents i
    join berths b on i.berth_id = b.id
    join wharfs w on w.id = i.wharf_id
    join terminals t on i.terminal_id = t.id
    join ports p on i.port_id = p.id
    join users u on i.created_by = u.id
    where i.id = $1;

-- name: GetIncidentLog :many
SELECT sqlc.embed(il),sqlc.embed(ili),sqlc.embed(f)
FROM incident_logs  il
    join incident_log_images ili on il.id = ili.incident_log_id
    join files f on ili.file_id = f.id
    where  il.incident_id=$1;





