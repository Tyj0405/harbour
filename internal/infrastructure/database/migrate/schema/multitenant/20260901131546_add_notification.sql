-- +goose Up
alter type task_status rename value 'not_completed' to 'incomplete';

create table notifications
(
    id         bigserial
        primary key,
    title      text                                  not null,
    content    text                                  not null,
    created_by bigint                                not null
        references users,
    created_at timestamptz default CURRENT_TIMESTAMP not null
);

create table notification_dispatches
(
    notification_id bigint                                not null
        references notifications,
    user_id         bigint                                not null
        references users,
    is_important    boolean     default FALSE             not null,
    sent_at         timestamptz default CURRENT_TIMESTAMP not null,
    read_at         timestamptz,
    primary key (notification_id, user_id)
);

-- +goose Down
alter type task_status rename value 'incomplete' to 'not_completed';

drop table notification_dispatches;

drop table notifications;