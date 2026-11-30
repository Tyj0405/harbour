-- +goose Up
create extension if not exists postgis;

create table tenants
(
    id         bigserial
        primary key,
    identifier text                                  not null
        unique,
    name       text                                  not null,
    created_at timestamptz default CURRENT_TIMESTAMP not null
);

-- +goose Down
drop table tenants;
