CREATE TABLE berths
(
    id             bigserial PRIMARY KEY,
    name           text        NOT NULL,
    identification text        NOT NULL,
    area           box2d       NOT NULL,
    maximum_dwt    integer     NOT NULL,
    wharf_id       bigint      NOT NULL REFERENCES wharfs (id),
    created_at     timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at     timestamptz
);

CREATE TABLE berth_supported_vessel_types
(
    berth_id    bigint      NOT NULL REFERENCES berths (id),
    vessel_type vessel_type NOT NULL,
    PRIMARY KEY (berth_id, vessel_type)
);