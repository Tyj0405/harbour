CREATE TABLE resources
(
    id          bigserial PRIMARY KEY,
    name        text NOT NULL,
    description text NOT NULL
);

CREATE TABLE resource_policies
(
    id          bigserial PRIMARY KEY,
    name        text   NOT NULL,
    description text   NOT NULL,
    resource_id bigint NOT NULL REFERENCES resources (id)
);

CREATE TABLE roles
(
    id         bigserial PRIMARY KEY,
    name       text   NOT NULL,
    remarks    text,
    created_by bigint NOT NULL REFERENCES users (id),
    tenant_id  bigint NOT NULL REFERENCES tenants (id)
);

CREATE TYPE policy_action AS ENUM ('allow', 'deny');

CREATE TABLE roles_policies
(
    role_id     bigint        NOT NULL REFERENCES roles (id),
    policy_id   bigint        NOT NULL REFERENCES resource_policies (id),
    sequence_no int           NOT NULL CHECK ( sequence_no > 0 ),
    action      policy_action NOT NULL,
    created_by  bigint        NOT NULL REFERENCES users (id),
    created_at  timestamptz   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, policy_id, sequence_no)
);