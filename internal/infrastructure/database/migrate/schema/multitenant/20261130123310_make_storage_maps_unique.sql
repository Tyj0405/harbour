-- +goose Up
alter table warehouse_cargos
    add constraint warehouse_cargos_cargo_id_key unique (cargo_id);
alter table container_yard_containers
    add constraint container_yard_container_id_key unique (container_id);

-- +goose Down
