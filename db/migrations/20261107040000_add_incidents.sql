-- +goose Up
CREATE TYPE incident_status AS ENUM (
    'open',
    'investigating',
    'resolving',
    'resolved',
    'not_planned'
);

CREATE TABLE incidents
(
    id          bigserial PRIMARY KEY,
    description text        NOT NULL,
    berth_id    bigint REFERENCES berths (id),
    wharf_id    bigint REFERENCES wharfs (id),
    terminal_id bigint REFERENCES terminals (id),
    port_id     bigint      NOT NULL REFERENCES ports (id),
    created_by  bigint      NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT incidents_at_most_one_specific_location
        CHECK (num_nonnulls(berth_id, wharf_id, terminal_id) <= 1)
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

CREATE INDEX incidents_port_id_id_idx
    ON incidents (port_id, id DESC);

CREATE INDEX incident_logs_incident_id_created_at_idx
    ON incident_logs (incident_id, created_at DESC, id DESC);

-- +goose Down
DROP TABLE incident_log_images;
DROP TABLE incident_logs;
DROP TABLE incidents;
DROP TYPE incident_status;
