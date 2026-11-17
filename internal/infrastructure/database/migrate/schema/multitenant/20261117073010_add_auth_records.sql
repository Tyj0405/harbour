-- +goose Up
create table user_auth_records
(
    id         bigserial
        primary key,
    user_id    bigint      not null
        references users (id),
    created_at timestamptz not null
        default current_timestamp,
    ip_address VARCHAR(45) not null
);

drop view user_role_policies_view;
CREATE VIEW active_user_role_policies_view AS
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
WHERE u.deleted_at IS NULL
GROUP BY 1, 2, 3, 4, 5, 6, 7;

-- +goose Down
drop table user_auth_records;

drop view active_user_role_policies_view;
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