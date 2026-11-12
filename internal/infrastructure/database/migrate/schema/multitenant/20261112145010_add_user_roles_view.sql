-- +goose Up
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

-- +goose Down
DROP VIEW user_role_policies_view;
