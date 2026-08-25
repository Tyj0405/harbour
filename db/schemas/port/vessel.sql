CREATE TYPE vessel_type AS ENUM ('container', 'tanker', 'breakbulk', 'bulk', 'reefer', 'roro', 'cruise');

CREATE TABLE vessels
(
    id               bigserial PRIMARY KEY,
    name             text        NOT NULL,
    type             vessel_type NOT NULL,
    imo              text        NOT NULL, -- https://en.wikipedia.org/wiki/IMO_number
    mmsi             char(9)     NOT NULL, -- https://en.wikipedia.org/wiki/Maritime_Mobile_Service_Identity
    callsign         text        NOT NULL, -- https://en.wikipedia.org/wiki/Maritime_call_sign
    dwt              integer     NOT NULL,
    owner_company_id bigint      NOT NULL REFERENCES companies (id)
);
