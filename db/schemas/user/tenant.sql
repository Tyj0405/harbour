CREATE TABLE tenants
(
    id           bigserial PRIMARY KEY,
    name         text        NOT NULL,
    company_id   bigint REFERENCES companies (id),
    root_user_id bigint      NOT NULL REFERENCES users (id),
    created_at   timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tenant_users
(
    id        bigserial PRIMARY KEY,
    tenant_id bigint NOT NULL REFERENCES tenants (id),
    user_id   bigint NOT NULL REFERENCES users (id),
    UNIQUE (tenant_id, user_id)
);