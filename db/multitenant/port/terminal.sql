CREATE TYPE terminal_type AS ENUM ('cargo', 'passenger');

CREATE TABLE terminals
(
    id         bigserial PRIMARY KEY,
    name       text          NOT NULL,
    type       terminal_type NOT NULL,
    area       box2d         NOT NULL,
    port_id    bigint        NOT NULL REFERENCES ports (id),
    created_at timestamptz   NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

