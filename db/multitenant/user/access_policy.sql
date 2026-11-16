CREATE TABLE roles
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    remarks    text,
    created_by bigint      NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TYPE policy_action AS ENUM ('allow', 'deny');

CREATE TABLE roles_policies
(
    role_id    bigint        NOT NULL REFERENCES roles (id),
    resource   varchar(50)   NOT NULL,
    action     policy_action NOT NULL,
    created_by bigint        NOT NULL REFERENCES users (id),
    created_at timestamptz   NOT NULL DEFAULT current_timestamp,
    PRIMARY KEY (role_id, resource)
);

CREATE TABLE user_roles
(
    user_id bigint NOT NULL REFERENCES users (id),
    role_id bigint NOT NULL REFERENCES roles (id),
    PRIMARY KEY (user_id, role_id)
);
