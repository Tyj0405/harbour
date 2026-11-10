CREATE TABLE wharfs
(
    id             bigserial PRIMARY KEY,
    name           text   NOT NULL,
    identification text   NOT NULL,
    area           box2d  NOT NULL,
    terminal_id    bigint NOT NULL REFERENCES terminals (id)
);

