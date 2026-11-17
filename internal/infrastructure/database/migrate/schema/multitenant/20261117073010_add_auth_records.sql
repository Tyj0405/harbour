-- +goose Up
create table user_auth_records
(
    id         bigserial
        primary key,
    user_id    bigint      not null
        references users (id),
    created_at timestamptz not null,
    ip_address VARCHAR(45) not null
);

-- +goose Down
drop table user_auth_records;
