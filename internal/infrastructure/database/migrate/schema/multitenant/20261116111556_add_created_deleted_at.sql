-- +goose Up
drop view user_role_policies_view;
CREATE VIEW user_role_policies_view AS
SELECT u.id,
       u.username,
       u.email,
       u.display_name,
       u.phone_number,
       u.hashed_password,
       u.jwt_version,
       coalesce(json_agg(json_build_object(
               'name', r.name,
               'policies', r.policies
                         )) FILTER (WHERE r.id IS NOT NULL), '[]')::json "roles" -- Youre stinky
FROM users u
         LEFT JOIN user_roles ur ON ur.user_id = u.id
         LEFT JOIN (SELECT r.id,
                           r.name,
                           coalesce(json_agg(json_build_object(
                                   'resource', rp.resource,
                                   'action', rp.action
                                             )) FILTER ( WHERE rp.role_id IS NOT NULL ), '[]')::json "policies"
                    FROM roles r
                             LEFT JOIN roles_policies rp ON rp.role_id = r.id
                    GROUP BY 1, 2) r ON r.id = ur.role_id
GROUP BY 1, 2, 3, 4, 5, 6, 7;

alter table cargos
    add column created_at timestamptz not null default current_timestamp;
alter table cargos
    add column deleted_at timestamptz;

alter table containers
    add column created_at timestamptz not null default current_timestamp;
alter table containers
    add column deleted_at timestamptz;

alter table onloading_labels
    alter column created_at set default current_timestamp;
alter table onloading_labels
    add column deleted_at timestamptz;

alter table shipping_labels
    alter column created_at set default current_timestamp;
alter table shipping_labels
    add column deleted_at timestamptz;

alter table unloading_labels
    alter column created_at set default current_timestamp;
alter table unloading_labels
    add column deleted_at timestamptz;

alter table companies
    add column created_at timestamptz not null default current_timestamp;
alter table companies
    add column deleted_at timestamptz;

alter table dashboard
    add column created_at timestamptz not null default current_timestamp;

alter table container_yards
    add column created_at timestamptz not null default current_timestamp;
alter table container_yards
    add column deleted_at timestamptz;

alter table liquid_tanks
    add column created_at timestamptz not null default current_timestamp;
alter table liquid_tanks
    add column deleted_at timestamptz;

alter table warehouses
    add column created_at timestamptz not null default current_timestamp;
alter table warehouses
    add column deleted_at timestamptz;

alter table anchorages
    add column created_at timestamptz not null default current_timestamp;
alter table anchorages
    add column deleted_at timestamptz;

alter table berths
    add column created_at timestamptz not null default current_timestamp;
alter table berths
    add column deleted_at timestamptz;

alter table channels
    add column created_at timestamptz not null default current_timestamp;
alter table channels
    add column deleted_at timestamptz;

alter table ports
    add column created_at timestamptz not null default current_timestamp;
alter table ports
    add column deleted_at timestamptz;

alter table terminals
    add column created_at timestamptz not null default current_timestamp;
alter table terminals
    add column deleted_at timestamptz;

alter table vessels
    add column created_at timestamptz not null default current_timestamp;
alter table vessels
    add column deleted_at timestamptz;

alter table wharfs
    add column created_at timestamptz not null default current_timestamp;
alter table wharfs
    add column deleted_at timestamptz;

alter table roles
    add column created_at timestamptz not null default current_timestamp;
alter table roles
    add column deleted_at timestamptz;

alter table sms_codes
    add column created_at timestamptz not null default current_timestamp;
alter table email_codes
    add column created_at timestamptz not null default current_timestamp;
alter table authenticator_apps
    add column created_at timestamptz not null default current_timestamp;
alter table temporary_one_time_codes
    add column created_at timestamptz not null default current_timestamp;

alter table incidents
    add column deleted_at timestamptz;

alter table notifications
    add column deleted_at timestamptz;

alter table tasks
    add column deleted_at timestamptz;

alter table users
    drop column two_factor_required;
alter table users
    add column deleted_at timestamptz;

alter table files
    add column created_at timestamptz not null default current_timestamp;
alter table files
    add column deleted_at timestamptz;

-- +goose Down
alter table cargos
    drop column created_at;
alter table cargos
    drop column deleted_at;

alter table containers
    drop column created_at;
alter table containers
    drop column deleted_at;

alter table onloading_labels
    drop column deleted_at;

alter table shipping_labels
    drop column deleted_at;

alter table unloading_labels
    drop column deleted_at;

alter table companies
    drop column created_at;
alter table companies
    drop column deleted_at;

alter table dashboard
    drop column created_at;

alter table container_yards
    drop column created_at;
alter table container_yards
    drop column deleted_at;

alter table liquid_tanks
    drop column created_at;
alter table liquid_tanks
    drop column deleted_at;

alter table warehouses
    drop column created_at;
alter table warehouses
    drop column deleted_at;

alter table anchorages
    drop column created_at;
alter table anchorages
    drop column deleted_at;

alter table berths
    drop column created_at;
alter table berths
    drop column deleted_at;

alter table channels
    drop column created_at;
alter table channels
    drop column deleted_at;

alter table ports
    drop column created_at;
alter table ports
    drop column deleted_at;

alter table terminals
    drop column created_at;
alter table terminals
    drop column deleted_at;

alter table vessels
    drop column created_at;
alter table vessels
    drop column deleted_at;

alter table wharfs
    drop column created_at;
alter table wharfs
    drop column deleted_at;

alter table roles
    drop column created_at;
alter table roles
    drop column deleted_at;

alter table sms_codes
    drop column created_at;
alter table email_codes
    drop column created_at;
alter table authenticator_apps
    drop column created_at;
alter table temporary_one_time_codes
    drop column created_at;

alter table incidents
    drop column deleted_at;

alter table notifications
    drop column deleted_at;

alter table tasks
    drop column deleted_at;

alter table users
    add column two_factor_required boolean default false;
alter table users
    drop column deleted_at;

alter table files
    drop column created_at;
alter table files
    drop column deleted_at;

drop view user_role_policies_view;
CREATE VIEW user_role_policies_view AS
SELECT u.id,
       u.username,
       u.email,
       u.display_name,
       u.phone_number,
       u.hashed_password,
       u.two_factor_required,
       u.jwt_version,
       coalesce(json_agg(json_build_object(
               'name', r.name,
               'policies', r.policies
                         )) FILTER (WHERE r.id IS NOT NULL), '[]')::json "roles" -- Youre stinky
FROM users u
         LEFT JOIN user_roles ur ON ur.user_id = u.id
         LEFT JOIN (SELECT r.id,
                           r.name,
                           coalesce(json_agg(json_build_object(
                                   'resource', rp.resource,
                                   'action', rp.action
                                             )) FILTER ( WHERE rp.role_id IS NOT NULL ), '[]')::json "policies"
                    FROM roles r
                             LEFT JOIN roles_policies rp ON rp.role_id = r.id
                    GROUP BY 1, 2) r ON r.id = ur.role_id
GROUP BY 1, 2, 3, 4, 5, 6, 7, 8;
