CREATE TYPE task_status AS ENUM ('pending', 'ongoing', 'completed', 'not_completed');

CREATE TABLE tasks
(
    id          bigserial PRIMARY KEY,
    user_id     bigint      NOT NULL REFERENCES users (id),
    port_id     bigint      NOT NULL REFERENCES ports (id),
    name        text        NOT NULL,
    description text        NOT NULL,
    start_at    timestamptz,
    end_at      timestamptz NOT NULL,
    created_by  bigint      NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE task_logs
(
    id          bigserial PRIMARY KEY,
    task_id     bigint      NOT NULL REFERENCES tasks (id),
    status      task_status NOT NULL,
    description text        NOT NULL,
    remarks     text,
    created_by  bigint      NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);
