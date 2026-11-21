-- name: GetOperationalResourceCounts :one
WITH active_ports AS (
    SELECT id FROM ports WHERE deleted_at IS NULL
), active_terminals AS (
    SELECT t.id FROM terminals t
    JOIN active_ports p ON p.id = t.port_id
    WHERE t.deleted_at IS NULL
), active_wharfs AS (
    SELECT w.id FROM wharfs w
    JOIN active_terminals t ON t.id = w.terminal_id
    WHERE w.deleted_at IS NULL
), active_infrastructure AS (
    SELECT id FROM active_ports
    UNION ALL SELECT id FROM active_terminals
    UNION ALL SELECT id FROM active_wharfs
    UNION ALL SELECT a.id FROM anchorages a JOIN active_ports p ON p.id = a.port_id WHERE a.deleted_at IS NULL
    UNION ALL SELECT c.id FROM channels c JOIN active_ports p ON p.id = c.port_id WHERE c.deleted_at IS NULL
    UNION ALL SELECT b.id FROM berths b JOIN active_wharfs w ON w.id = b.wharf_id WHERE b.deleted_at IS NULL
    UNION ALL SELECT c.id FROM container_yards c JOIN active_wharfs w ON w.id = c.wharf_id WHERE c.deleted_at IS NULL
    UNION ALL SELECT l.id FROM liquid_tanks l JOIN active_wharfs w ON w.id = l.wharf_id WHERE l.deleted_at IS NULL
    UNION ALL SELECT s.id FROM warehouses s JOIN active_wharfs w ON w.id = s.wharf_id WHERE s.deleted_at IS NULL
)
SELECT (SELECT count(*) FROM companies WHERE deleted_at IS NULL)::bigint AS company_count,
       (SELECT count(*) FROM users WHERE deleted_at IS NULL)::bigint AS user_count,
       (SELECT count(*) FROM active_infrastructure)::bigint AS infrastructure_count;

CREATE TABLE dashboard
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    port_id    bigint      NOT NULL REFERENCES ports (id),
    created_by bigint      NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp
);

CREATE TABLE dashboard_layouts
(
    id           bigserial PRIMARY KEY,
    dashboard_id bigint      NOT NULL REFERENCES dashboard (id),
    component    varchar(50) NOT NULL,
    title        text        NOT NULL,
    data         json        NOT NULL
);

CREATE TABLE port_default_dashboard_preferences
(
    port_id      bigint NOT NULL REFERENCES ports (id),
    dashboard_id bigint NOT NULL REFERENCES dashboard (id),
    PRIMARY KEY (port_id, dashboard_id)
);

CREATE TABLE user_dashboard_preferences
(
    user_id      bigint NOT NULL REFERENCES users (id),
    dashboard_id bigint NOT NULL REFERENCES dashboard (id),
    PRIMARY KEY (user_id, dashboard_id)
);
