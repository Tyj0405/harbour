-- +goose Up
alter table vessel_navigation_status
    alter column coordinate drop not null;

-- +goose Down
alter table vessel_navigation_status
    alter column coordinate set not null;