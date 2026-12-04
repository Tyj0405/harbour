-- +goose Up
insert into users (username)
values ('SYSTEM');

with role_ids as (
    insert into roles (name, remarks, created_by)
        values ('Admin', 'SYSTEM GENERATED', (SELECT id FROM users WHERE username = 'SYSTEM'))
        returning id, created_by)
insert
into roles_policies (role_id, resource, action, created_by)
select role_ids.id, 1, 'allow', role_ids.created_by
from role_ids;

-- +goose Down
