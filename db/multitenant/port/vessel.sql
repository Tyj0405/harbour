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

-- name: CountVessel :one
SELECT COUNT(*)
FROM vessels v
WHERE (@show_soft_deleted::boolean OR deleted_at IS NOT NULL);

-- name: ListVessels :many
SELECT sqlc.embed(v),
       sqlc.embed(vns),
       a.name  "anchorage_name",
       ch.name "channel_name",
       b.name  "berth_name",
       c.name  "owner_company_name"
FROM vessels v
         JOIN vessel_navigation_status vns ON v.id = vns.vessel_id
         LEFT JOIN anchorages a on vns.anchorage_id = a.id
         LEFT JOIN channels ch on vns.channel_id = ch.id
         LEFT JOIN berths b on vns.berth_id = b.id
         LEFT JOIN companies c on v.owner_company_id = c.id
WHERE (@show_soft_deleted::boolean OR v.deleted_at IS NOT NULL)
OFFSET sqlc.arg('offset') LIMIT sqlc.arg('limit');

-- name: GetVesselById :one
SELECT sqlc.embed(v),
       sqlc.embed(vns),
       a.name  "anchorage_name",
       ch.name "channel_name",
       b.name  "berth_name",
       c.name  "owner_company_name"
FROM vessels v
         JOIN vessel_navigation_status vns ON v.id = vns.vessel_id
         LEFT JOIN anchorages a on vns.anchorage_id = a.id
         LEFT JOIN channels ch on vns.channel_id = ch.id
         LEFT JOIN berths b on vns.berth_id = b.id
         LEFT JOIN companies c on v.owner_company_id = c.id
WHERE v.id = $1
  AND (@show_soft_deleted::boolean OR v.deleted_at IS NOT NULL);

-- name: SoftDeleteVessel :exec
UPDATE vessels
SET deleted_at = current_timestamp
WHERE id = $1;

-- name: InsertVessel :one
INSERT INTO vessels (name, type, imo, mmsi, callsign, dwt, owner_company_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: InsertVesselNavigationStatus :exec
INSERT INTO vessel_navigation_status (vessel_id, coordinate, status, anchorage_id, channel_id, berth_id)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateVessel :exec
UPDATE vessels
SET name = coalesce(sqlc.narg('name'), name),
    type = coalesce(sqlc.narg('type'), type),
    imo = CASE WHEN @imo_do_update::boolean
        THEN sqlc.narg('imo') ELSE imo END,
    mmsi = CASE WHEN @mmsi_do_update::boolean
        THEN sqlc.narg('mmsi') ELSE mmsi END,
    callsign = CASE WHEN @callsign_do_update::boolean
        THEN sqlc.narg('callsign') ELSE callsign END,
    dwt = coalesce(sqlc.narg('dwt'), dwt),
    owner_company_id = CASE WHEN @owner_company_do_update::boolean
        THEN sqlc.narg('owner_company_id') ELSE owner_company_id END
WHERE id = $1 AND deleted_at IS NOT NULL;

-- name: UpdateVesselNavigationStatus :exec
UPDATE vessel_navigation_status
SET coordinate = CASE WHEN @coordinate_do_update::boolean
        THEN sqlc.narg('coordinate') ELSE coordinate END,
    status = coalesce(sqlc.narg('status'), status),
    anchorage_id = @anchorage_id,
    channel_id = @channel_id,
    berth_id = @berth_id
WHERE vessel_id = $1 AND deleted_at IS NOT NULL;
