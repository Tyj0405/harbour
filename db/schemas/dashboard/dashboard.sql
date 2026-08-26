CREATE TABLE dashboard_components
(
    id          bigserial PRIMARY KEY,
    name        text NOT NULL,
    description text NOT NULL
);

CREATE TABLE dashboard
(
    id         bigserial PRIMARY KEY,
    name       text   NOT NULL,
    port_id    bigint NOT NULL REFERENCES ports (id),
    created_by bigint NOT NULL REFERENCES users (id)
);

CREATE TABLE dashboard_layouts
(
    id           bigserial PRIMARY KEY,
    dashboard_id bigint NOT NULL REFERENCES dashboard (id),
    component_id bigint NOT NULL REFERENCES dashboard_components (id),
    title        text   NOT NULL,
    data         json   NOT NULL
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