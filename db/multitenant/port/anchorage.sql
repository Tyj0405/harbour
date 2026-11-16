CREATE TABLE anchorages
(
    id                    bigserial PRIMARY KEY,
    name                  text        NOT NULL,
    identification        text        NOT NULL,
    area                  box2d       NOT NULL,
    maximum_length_m      integer,
    maximum_draft_depth_m integer,
    port_id               bigint      NOT NULL REFERENCES ports (id),
    created_at            timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at            timestamptz
);
