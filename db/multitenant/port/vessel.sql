CREATE TYPE vessel_type AS ENUM ('container', 'tanker', 'breakbulk', 'bulk', 'reefer', 'roro', 'cruise');

CREATE TABLE vessels
(
    id               bigserial PRIMARY KEY,
    name             text        NOT NULL,
    type             vessel_type NOT NULL,
    imo              text,    -- https://en.wikipedia.org/wiki/IMO_number
    mmsi             char(9), -- https://en.wikipedia.org/wiki/Maritime_Mobile_Service_Identity
    callsign         text,    -- https://en.wikipedia.org/wiki/Maritime_call_sign
    dwt              integer     NOT NULL,
    owner_company_id bigint REFERENCES companies (id),
    created_at       timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at       timestamptz
);

CREATE TYPE navigation_status AS ENUM ('underway', 'docking', 'anchored', 'moored');

--- used for vessel progress strip
CREATE TABLE vessel_navigation_status
(
    vessel_id    bigint PRIMARY KEY REFERENCES vessels (id),
    coordinate   geometry          NOT NULL,
    status       navigation_status NOT NULL,
    anchorage_id bigint REFERENCES anchorages (id),
    channel_id   bigint REFERENCES channels (id),
    berth_id     bigint REFERENCES berths (id),
    CHECK ((anchorage_id IS NOT NULL)::integer +
           (channel_id IS NOT NULL)::integer +
           (berth_id IS NOT NULL)::integer <= 1)
);

--- For vessel type: container
CREATE TABLE vessel_containers
(
    vessel_id    bigint NOT NULL REFERENCES vessels (id),
    container_id bigint NOT NULL REFERENCES containers (id),
    PRIMARY KEY (vessel_id, container_id)
);