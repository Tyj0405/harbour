CREATE TABLE ports
(
    id        bigserial PRIMARY KEY,
    name      text   NOT NULL,
    callsign  text   NOT NULL,
    area      box2d  NOT NULL,
    tenant_id bigint NOT NULL REFERENCES tenants (id)
);

