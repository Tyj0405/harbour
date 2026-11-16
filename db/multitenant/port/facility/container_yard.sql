CREATE TABLE container_yards
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    area       box2d       NOT NULL,
    wharf_id   bigint      NOT NULL REFERENCES wharfs (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TABLE container_yard_containers
(
    container_yard_id bigint      NOT NULL REFERENCES container_yards (id),
    container_id      bigint      NOT NULL REFERENCES containers (id),
    entered_at        timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (container_yard_id, container_id)
);