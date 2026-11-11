CREATE TABLE notifications
(
    id         bigserial PRIMARY KEY,
    title      text        NOT NULL,
    content    text        NOT NULL,
    created_by bigint      NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE notification_dispatches
(
    notification_id bigint      NOT NULL REFERENCES notifications (id),
    user_id         bigint      NOT NULL REFERENCES users (id),
    is_important    boolean     NOT NULL DEFAULT FALSE,
    sent_at         timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    read_at         timestamptz,
    PRIMARY KEY (notification_id, user_id)
);