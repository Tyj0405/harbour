CREATE TYPE terminal_type AS ENUM ('cargo', 'passenger');

CREATE TABLE terminals
(
    id      bigserial PRIMARY KEY,
    name    text          NOT NULL,
    type    terminal_type NOT NULL,
    port_id bigint        NOT NULL REFERENCES ports (id)
);

