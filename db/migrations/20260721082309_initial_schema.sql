-- +goose Up
create type terminal_type as enum ('cargo', 'passenger');

create type vessel_type as enum ('container', 'tanker', 'breakbulk', 'bulk', 'reefer', 'roro', 'cruise');

create table addresses
(
    id           bigserial
        primary key,
    unit_no      text not null,
    address1     text not null,
    address2     text,
    address3     text,
    city         text not null,
    state        text not null,
    postcode     text not null,
    country_code text not null,
    coordinate   geography
);

CREATE TABLE cargos
(
    id            bigserial PRIMARY KEY,
    name          text    NOT NULL,
    description   text    NOT NULL,
    quantity      unit    NOT NULL,
    unit_height_m decimal NOT NULL,
    unit_width_m  decimal NOT NULL,
    unit_length_m decimal NOT NULL
);

create table companies
(
    id                bigserial
        primary key,
    name              text         not null,
    registration_code text         not null,
    email             varchar(254) not null,
    phone_number      text         not null
);

create table company_addresses
(
    company_id bigint not null
        references companies,
    address_id bigint not null
        references addresses,
    primary key (company_id, address_id)
);

create table container_standardized_sizes
(
    id        bigserial
        primary key,
    width_ft  integer not null,
    length_ft integer not null,
    height_ft integer not null
);

create table containers
(
    id      bigserial
        primary key,
    cin     char(11) not null,
    size_id bigint   not null
        references container_standardized_sizes
);

create table container_cargos
(
    container_id bigint not null
        references containers,
    cargo_id     bigint not null
        references cargos,
    primary key (container_id, cargo_id)
);

create table shipping_labels
(
    id                  bigserial
        primary key,
    company_id          bigint      not null
        references companies,
    shipping_company_id bigint      not null
        references companies,
    remarks             text,
    created_at          timestamptz not null
);

create table shipping_list_items
(
    id                bigint
        primary key,
    shipping_label_id bigint not null
        references shipping_labels,
    cargo_id          bigint not null
        references cargos,
    remarks           text,
    unique (shipping_label_id, cargo_id)
);

create table shipping_routes
(
    shipping_label_id bigint  not null
        references shipping_labels,
    order_no          integer not null,
    address_id        bigint  not null
        references addresses,
    callsign          text,
    primary key (shipping_label_id, order_no)
);

create table users
(
    id                  bigserial
        primary key,
    username            text        not null,
    email               varchar(254)
        unique,
    phone_number        text
        unique,
    hashed_password     text,
    two_factor_required boolean     not null default FALSE,
    created_at          timestamptz not null default CURRENT_TIMESTAMP
);

create table authenticator_apps
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users,
    name    text   not null,
    secret  text   not null
);

create table backup_codes
(
    id      bigserial
        primary key,
    user_id bigint not null
        references users,
    code    text   not null,
    unique (user_id, code)
);

create table email_codes
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table email_passwords
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table files
(
    id          bigserial
        primary key,
    filename    text    not null,
    url         text    not null,
    size_kb     integer not null,
    mimetype    text    not null,
    uploader_id bigint  not null
        references users
);

create table company_profile_images
(
    company_id bigint not null
        references companies,
    file_id    bigint not null
        references files,
    primary key (company_id, file_id)
);

create table sms_codes
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table temporary_one_time_codes
(
    id        bigserial
        primary key,
    user_id   bigint      not null
        references users,
    code      text        not null,
    expire_at timestamptz not null,
    used      boolean default FALSE
);

create table tenants
(
    id           bigserial
        primary key,
    name         text                                  not null,
    company_id   bigint
        references companies,
    root_user_id bigint                                not null
        references users,
    created_at   timestamptz default CURRENT_TIMESTAMP not null
);

create table ports
(
    id        bigserial
        primary key,
    name      text   not null,
    callsign  text   not null,
    tenant_id bigint not null
        references tenants
);

create table anchorages
(
    id                    bigserial
        primary key,
    name                  text   not null,
    identification        text   not null,
    maximum_length_m      integer,
    maximum_draft_depth_m integer,
    port_id               bigint not null
        references ports
);

create table channels
(
    id                    bigserial
        primary key,
    name                  text   not null,
    identification        text   not null,
    maximum_length_m      integer,
    maximum_draft_depth_m integer,
    port_id               bigint not null
        references ports
);

create table tenant_users
(
    id        bigserial
        primary key,
    tenant_id bigint not null
        references tenants,
    user_id   bigint not null
        references users,
    unique (tenant_id, user_id)
);

create table terminals
(
    id      bigserial
        primary key,
    name    text          not null,
    type    terminal_type not null,
    port_id bigint        not null
        references ports
);

create table username_passwords
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table vessel
(
    id               bigserial
        primary key,
    name             text        not null,
    type             vessel_type not null,
    imo              text        not null,
    mmsi             char(9)     not null,
    callsign         text        not null,
    dwt              integer     not null,
    owner_company_id bigint      not null
        references companies
);

create table unloading_labels
(
    id                bigserial
        primary key,
    shipping_label_id bigint      not null
        references shipping_labels,
    vessel_id         bigint      not null
        references vessel,
    remarks           text,
    created_at        timestamptz not null
);

create table unloading_list_items
(
    id                 bigserial
        primary key,
    unloading_label_id bigint not null
        references unloading_labels,
    cargo_id           bigint not null
        references cargos,
    remarks            text,
    unique (unloading_label_id, cargo_id)
);

create table unloading_list_item_images
(
    unloading_list_item_id bigint not null
        references unloading_list_items,
    file_id                bigint not null
        references files,
    remarks                text,
    primary key (unloading_list_item_id, file_id)
);

create table wharfs
(
    id             bigserial
        primary key,
    name           text   not null,
    identification text   not null,
    terminal_id    bigint not null
        references terminals
);

create table berths
(
    id             bigserial
        primary key,
    name           text    not null,
    identification text    not null,
    maximum_dwt    integer not null,
    wharf_id       bigint  not null
        references wharfs
);

create table berth_supported_vessel_types
(
    berth_id    bigint      not null
        references berths,
    vessel_type vessel_type not null,
    primary key (berth_id, vessel_type)
);

create table container_yards
(
    id       bigserial
        primary key,
    name     text   not null,
    wharf_id bigint not null
        references wharfs
);

create table container_yard_containers
(
    container_yard_id bigint                                not null
        references container_yards,
    container_id      bigint                                not null
        references containers,
    entered_at        timestamptz default CURRENT_TIMESTAMP not null,
    primary key (container_yard_id, container_id)
);

create table liquid_tanks
(
    id               bigserial
        primary key,
    name             text    not null,
    maximum_volume_l integer not null,
    wharf_id         bigint  not null
        references wharfs
);

create table warehouses
(
    id       bigserial
        primary key,
    name     text   not null,
    wharf_id bigint not null
        references wharfs
);

create table warehouse_cargos
(
    warehouse_id bigint                                not null
        references warehouses,
    cargo_id     bigint                                not null
        references cargos,
    entered_at   timestamptz default CURRENT_TIMESTAMP not null,
    primary key (warehouse_id, cargo_id)
);

-- +goose Down
drop type terminal_type;

drop type vessel_type;

drop table anchorages;

drop table authenticator_apps;

drop table backup_codes;

drop table berth_supported_vessel_types;

drop table berths;

drop table channels;

drop table company_addresses;

drop table company_profile_images;

drop table container_cargos;

drop table container_yard_containers;

drop table container_yards;

drop table containers;

drop table container_standardized_sizes;

drop table email_codes;

drop table email_passwords;

drop table liquid_tanks;

drop table shipping_list_items;

drop table shipping_routes;

drop table addresses;

drop table sms_codes;

drop table temporary_one_time_codes;

drop table tenant_users;

drop table unloading_list_item_images;

drop table files;

drop table unloading_list_items;

drop table unloading_labels;

drop table shipping_labels;

drop table username_passwords;

drop table vessel;

drop table warehouse_cargos;

drop table cargos;

drop table warehouses;

drop table wharfs;

drop table terminals;

drop table ports;

drop table tenants;

drop table companies;

drop table users;

