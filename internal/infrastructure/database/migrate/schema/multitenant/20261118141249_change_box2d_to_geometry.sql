-- +goose Up
alter table ports
    alter column area type geometry using (area::geometry);
alter table ports
    alter column area drop not null;

alter table anchorages
    alter column area type geometry using (area::geometry);
alter table anchorages
    alter column area drop not null;

alter table berths
    alter column area type geometry using (area::geometry);
alter table berths
    alter column area drop not null;

alter table channels
    alter column area type geometry using (area::geometry);
alter table channels
    alter column area drop not null;

alter table terminals
    alter column area type geometry using (area::geometry);
alter table terminals
    alter column area drop not null;

alter table wharfs
    alter column area type geometry using (area::geometry);
alter table wharfs
    alter column area drop not null;

alter table container_yards
    alter column area type geometry using (area::geometry);
alter table container_yards
    alter column area drop not null;

alter table liquid_tanks
    alter column area type geometry using (area::geometry);
alter table liquid_tanks
    alter column area drop not null;

alter table warehouses
    alter column area type geometry using (area::geometry);
alter table warehouses
    alter column area drop not null;

-- +goose Down
alter table ports
    alter column area type box2d using (area::box2d);
alter table ports
    alter column area set not null;

alter table anchorages
    alter column area type box2d using (area::box2d);
alter table anchorages
    alter column area set not null;

alter table berths
    alter column area type box2d using (area::box2d);
alter table berths
    alter column area set not null;

alter table channels
    alter column area type box2d using (area::box2d);
alter table channels
    alter column area set not null;

alter table terminals
    alter column area type box2d using (area::box2d);
alter table terminals
    alter column area set not null;

alter table wharfs
    alter column area type box2d using (area::box2d);
alter table wharfs
    alter column area set not null;

alter table container_yards
    alter column area type box2d using (area::box2d);
alter table container_yards
    alter column area set not null;

alter table liquid_tanks
    alter column area type box2d using (area::box2d);
alter table liquid_tanks
    alter column area set not null;

alter table warehouses
    alter column area type box2d using (area::box2d);
alter table warehouses
    alter column area set not null;