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