-- +goose Up
drop view active_user_role_policies_view;
alter table roles_policies
    alter column resource type bigint using (REGEXP_REPLACE(COALESCE(resource::character varying, '0'), '[^0-9]*',
                                                            '0')::bigint);

-- +goose Down
alter table roles_policies
    alter column resource type varchar(50) using (resource::varchar(50));
