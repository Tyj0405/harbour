-- name: GetOperationalResourceCounts :one
WITH active_ports AS (
    SELECT id FROM ports WHERE deleted_at IS NULL
), active_terminals AS (
    SELECT t.id FROM terminals t
    JOIN active_ports p ON p.id = t.port_id
    WHERE t.deleted_at IS NULL
), active_wharfs AS (
    SELECT w.id FROM wharfs w
    JOIN active_terminals t ON t.id = w.terminal_id
    WHERE w.deleted_at IS NULL
), active_infrastructure AS (
    SELECT id FROM active_ports
    UNION ALL SELECT id FROM active_terminals
    UNION ALL SELECT id FROM active_wharfs
    UNION ALL SELECT a.id FROM anchorages a JOIN active_ports p ON p.id = a.port_id WHERE a.deleted_at IS NULL
    UNION ALL SELECT c.id FROM channels c JOIN active_ports p ON p.id = c.port_id WHERE c.deleted_at IS NULL
    UNION ALL SELECT b.id FROM berths b JOIN active_wharfs w ON w.id = b.wharf_id WHERE b.deleted_at IS NULL
    UNION ALL SELECT c.id FROM container_yards c JOIN active_wharfs w ON w.id = c.wharf_id WHERE c.deleted_at IS NULL
    UNION ALL SELECT l.id FROM liquid_tanks l JOIN active_wharfs w ON w.id = l.wharf_id WHERE l.deleted_at IS NULL
    UNION ALL SELECT s.id FROM warehouses s JOIN active_wharfs w ON w.id = s.wharf_id WHERE s.deleted_at IS NULL
)
SELECT (SELECT count(*) FROM companies WHERE deleted_at IS NULL)::bigint AS company_count,
       (SELECT count(*) FROM users WHERE deleted_at IS NULL)::bigint AS user_count,
       (SELECT count(*) FROM active_infrastructure)::bigint AS infrastructure_count;

CREATE TABLE dashboard
(
    id         bigserial PRIMARY KEY,
    name       text        NOT NULL,
    port_id    bigint      NOT NULL REFERENCES ports (id),
    created_by bigint      NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp
);

CREATE TABLE dashboard_layouts
(
    id           bigserial PRIMARY KEY,
    dashboard_id bigint      NOT NULL REFERENCES dashboard (id),
    component    varchar(50) NOT NULL,
    title        text        NOT NULL,
    data         json        NOT NULL
);

CREATE TABLE port_default_dashboard_preferences
(
    port_id      bigint NOT NULL REFERENCES ports (id),
    dashboard_id bigint NOT NULL REFERENCES dashboard (id),
    PRIMARY KEY (port_id, dashboard_id)
);

CREATE TABLE user_dashboard_preferences
(
    user_id      bigint NOT NULL REFERENCES users (id),
    dashboard_id bigint NOT NULL REFERENCES dashboard (id),
    PRIMARY KEY (user_id, dashboard_id)
);


-- name: ListDashboards :many
SELECT d.*, p.name AS port_name, u.username AS creator_name,
 EXISTS(SELECT 1 FROM user_dashboard_preferences up WHERE up.dashboard_id=d.id AND up.user_id=sqlc.arg(user_id)) AS is_my_preference,
 EXISTS(SELECT 1 FROM port_default_dashboard_preferences dp WHERE dp.dashboard_id=d.id AND dp.port_id=d.port_id) AS is_port_default,
 count(*) OVER()::bigint AS total_count
FROM dashboard d JOIN ports p ON p.id=d.port_id JOIN users u ON u.id=d.created_by
WHERE p.deleted_at IS NULL
 AND (d.created_by=sqlc.arg(user_id) OR EXISTS(SELECT 1 FROM port_default_dashboard_preferences dp WHERE dp.dashboard_id=d.id AND dp.port_id=d.port_id))
 AND (sqlc.arg(search_query)::text='' OR d.name ILIKE '%'||sqlc.arg(search_query)::text||'%')
 AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]),0)=0 OR d.port_id=ANY(sqlc.arg(port_ids)::bigint[]))
 AND (COALESCE(cardinality(sqlc.arg(creator_ids)::bigint[]),0)=0 OR d.created_by=ANY(sqlc.arg(creator_ids)::bigint[]))
 AND (sqlc.narg(my_preference)::boolean IS NULL OR EXISTS(SELECT 1 FROM user_dashboard_preferences up WHERE up.dashboard_id=d.id AND up.user_id=sqlc.arg(user_id))=sqlc.narg(my_preference)::boolean)
 AND (sqlc.narg(port_default)::boolean IS NULL OR EXISTS(SELECT 1 FROM port_default_dashboard_preferences dp WHERE dp.dashboard_id=d.id AND dp.port_id=d.port_id)=sqlc.narg(port_default)::boolean)
ORDER BY d.id DESC LIMIT sqlc.arg(result_limit)::integer OFFSET sqlc.arg(result_offset)::bigint;

-- name: GetDashboard :one
SELECT d.*, p.name AS port_name, u.username AS creator_name,
 EXISTS(SELECT 1 FROM user_dashboard_preferences up WHERE up.dashboard_id=d.id AND up.user_id=sqlc.arg(user_id)) AS is_my_preference,
 EXISTS(SELECT 1 FROM port_default_dashboard_preferences dp WHERE dp.dashboard_id=d.id AND dp.port_id=d.port_id) AS is_port_default
FROM dashboard d JOIN ports p ON p.id=d.port_id JOIN users u ON u.id=d.created_by
WHERE d.id=sqlc.arg(id) AND p.deleted_at IS NULL
 AND (d.created_by=sqlc.arg(user_id) OR EXISTS(SELECT 1 FROM port_default_dashboard_preferences dp WHERE dp.dashboard_id=d.id AND dp.port_id=d.port_id));

-- name: ListDashboardLayouts :many
SELECT * FROM dashboard_layouts WHERE dashboard_id=$1 ORDER BY (data->>'position')::bigint, id;

-- name: CreateDashboard :one
INSERT INTO dashboard(name,port_id,created_by)
SELECT sqlc.arg(name),p.id,sqlc.arg(created_by) FROM ports p WHERE p.id=sqlc.arg(port_id) AND p.deleted_at IS NULL RETURNING *;

-- name: UpdateDashboard :one
UPDATE dashboard d SET name=COALESCE(sqlc.narg(name)::text,d.name),port_id=COALESCE(sqlc.narg(port_id)::bigint,d.port_id)
WHERE d.id=sqlc.arg(id) AND d.created_by=sqlc.arg(user_id)
 AND EXISTS(SELECT 1 FROM ports p WHERE p.id=COALESCE(sqlc.narg(port_id)::bigint,d.port_id) AND p.deleted_at IS NULL)
RETURNING d.*;

-- name: RemoveDashboardLayouts :exec
DELETE FROM dashboard_layouts WHERE dashboard_id=$1;

-- name: InsertDashboardLayouts :exec
INSERT INTO dashboard_layouts(dashboard_id,component,title,data)
SELECT sqlc.arg(dashboard_id),item.component,item.title,item.data
FROM jsonb_to_recordset(sqlc.arg(layouts)::jsonb) AS item(component text,title text,data json);

-- name: ClearMyDashboardPreference :exec
DELETE FROM user_dashboard_preferences up USING dashboard d
WHERE up.dashboard_id=d.id AND d.port_id=sqlc.arg(port_id) AND up.user_id=sqlc.arg(user_id);

-- name: AddMyDashboardPreference :exec
INSERT INTO user_dashboard_preferences(user_id,dashboard_id) VALUES($1,$2) ON CONFLICT DO NOTHING;

-- name: RemoveMyDashboardPreference :exec
DELETE FROM user_dashboard_preferences WHERE user_id=$1 AND dashboard_id=$2;

-- name: ClearPortDashboardPreference :exec
DELETE FROM port_default_dashboard_preferences WHERE port_id=$1;

-- name: AddPortDashboardPreference :exec
INSERT INTO port_default_dashboard_preferences(port_id,dashboard_id) VALUES($1,$2) ON CONFLICT DO NOTHING;

-- name: RemovePortDashboardPreference :exec
DELETE FROM port_default_dashboard_preferences WHERE port_id=$1 AND dashboard_id=$2;

-- name: LockDashboardPreferenceUser :one
SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE;

-- name: LockDashboardPreferencePort :one
SELECT id FROM ports WHERE id=$1 AND deleted_at IS NULL FOR UPDATE;

-- One tenant snapshot: port-scoped incidents/tasks, tenant-wide cargo/movements.
-- name: GetDashboardOperationalOverview :one
WITH incident_data AS (
 SELECT i.id,i.created_at,
 COALESCE((SELECT l.status::text FROM incident_logs l WHERE l.incident_id=i.id ORDER BY l.created_at DESC,l.id DESC LIMIT 1),'open') AS status,
 jsonb_build_object('info', jsonb_build_object('id',i.id,'description',i.description,
 'port',jsonb_build_object('id',p.id,'name',p.name),
 'createdBy',jsonb_build_object('id',u.id,'username',u.username),'createdAt',i.created_at),
 'evidenceCount',(SELECT count(*) FROM incident_log_images img JOIN incident_logs l ON l.id=img.incident_log_id WHERE l.incident_id=i.id)) AS info
 FROM incidents i JOIN ports p ON p.id=i.port_id JOIN users u ON u.id=i.created_by
 WHERE i.deleted_at IS NULL AND i.port_id=sqlc.arg(port_id)
), dashboard_incidents AS (
 SELECT id,created_at,status,info || jsonb_build_object('latestStatus', CASE status WHEN 'open' THEN 1 WHEN 'investigating' THEN 2 WHEN 'resolving' THEN 3 WHEN 'resolved' THEN 4 WHEN 'not_planned' THEN 5 END) AS summary FROM incident_data
), task_data AS (
 SELECT t.id,t.created_at,
 COALESCE((SELECT l.status::text FROM task_logs l WHERE l.task_id=t.id ORDER BY l.created_at DESC,l.id DESC LIMIT 1),'pending') AS status,
 jsonb_build_object('info',jsonb_strip_nulls(jsonb_build_object('id',t.id,'name',t.name,'description',t.description,
 'assignedUser',jsonb_build_object('id',a.id,'username',a.username),'port',jsonb_build_object('id',p.id,'name',p.name),
 'createdBy',jsonb_build_object('id',u.id,'username',u.username),'startAt',t.start_at,'endAt',t.end_at,'createdAt',t.created_at))) AS info
 FROM tasks t JOIN ports p ON p.id=t.port_id JOIN users u ON u.id=t.created_by JOIN users a ON a.id=t.user_id
 WHERE t.deleted_at IS NULL AND t.port_id=sqlc.arg(port_id)
), dashboard_tasks AS (
 SELECT id,created_at,status,CASE status WHEN 'pending' THEN 1 WHEN 'ongoing' THEN 2 WHEN 'completed' THEN 3 WHEN 'incomplete' THEN 4 END AS status_id,
 info || jsonb_build_object('latestStatus', CASE status WHEN 'pending' THEN 1 WHEN 'ongoing' THEN 2 WHEN 'completed' THEN 3 WHEN 'incomplete' THEN 4 END) AS summary FROM task_data
), movement_data AS (
 SELECT m.shipping_label_id AS id,1 AS kind,m.created_at,m.vessel_id,m.remarks FROM onloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
 UNION ALL
 SELECT m.shipping_label_id,2,m.created_at,m.vessel_id,m.remarks FROM unloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
), recent_movements AS (
 SELECT * FROM movement_data ORDER BY created_at DESC,kind,id DESC LIMIT sqlc.arg(recent_limit)::integer
), movements AS (
 SELECT m.id,m.kind,m.created_at,jsonb_build_object('shippingMovement',jsonb_strip_nulls(jsonb_build_object(
 'id',m.id,'shippingLabelId',m.id,'movementType',m.kind,'createdAt',m.created_at,'remarks',m.remarks,
 'vessel',jsonb_build_object('id',v.id,'name',v.name))),
 'items',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',c.id,'name',c.name)) FROM cargos c WHERE c.deleted_at IS NULL AND c.id IN (
 SELECT cargo_id FROM onloading_list_items WHERE m.kind=1 AND onloading_label_id=m.id
 UNION SELECT cargo_id FROM unloading_list_items WHERE m.kind=2 AND unloading_label_id=m.id)), '[]'::jsonb),
 'evidenceCount',CASE m.kind WHEN 1 THEN (SELECT count(*) FROM onloading_list_item_images img JOIN onloading_list_items item ON item.id=img.onloading_list_item_id JOIN cargos c ON c.id=item.cargo_id WHERE item.onloading_label_id=m.id AND c.deleted_at IS NULL)
 ELSE (SELECT count(*) FROM unloading_list_item_images img JOIN unloading_list_items item ON item.id=img.unloading_list_item_id JOIN cargos c ON c.id=item.cargo_id WHERE item.unloading_label_id=m.id AND c.deleted_at IS NULL) END) AS summary
 FROM recent_movements m JOIN vessels v ON v.id=m.vessel_id
), activities AS (
 SELECT id,1 AS kind,created_at,jsonb_build_object('incident',summary,'occurredAt',created_at) AS activity FROM dashboard_incidents
 UNION ALL SELECT id,2,created_at,jsonb_build_object('task',summary,'occurredAt',created_at) FROM dashboard_tasks
 UNION ALL SELECT id,kind+2,created_at,jsonb_build_object('cargoMovement',summary,'occurredAt',created_at) FROM movements
)
SELECT jsonb_build_object(
 'port',jsonb_build_object('id',p.id,'name',p.name),'generatedAt',current_timestamp,
 'openIncidentCount',(SELECT count(*) FROM dashboard_incidents WHERE status<>'resolved'),'totalIncidentCount',(SELECT count(*) FROM dashboard_incidents),
 'activeTaskCount',(SELECT count(*) FROM dashboard_tasks WHERE status IN ('pending','ongoing')),'totalTaskCount',(SELECT count(*) FROM dashboard_tasks),
 'cargoRecordCount',(SELECT count(*) FROM cargos WHERE deleted_at IS NULL),'shippingMovementCount',(SELECT count(*) FROM movement_data),
 'recentIncidents',COALESCE((SELECT jsonb_agg(summary ORDER BY created_at DESC,id DESC) FROM (SELECT * FROM dashboard_incidents ORDER BY created_at DESC,id DESC LIMIT sqlc.arg(recent_limit)::integer) r),'[]'::jsonb),
 'taskStatusCounts',COALESCE((SELECT jsonb_agg(jsonb_build_object('status',status_id,'count',n)) FROM (SELECT status_id,count(*) AS n FROM dashboard_tasks GROUP BY status_id) r),'[]'::jsonb),
 'latestShippingMovements',COALESCE((SELECT jsonb_agg(summary ORDER BY created_at DESC,kind,id DESC) FROM movements),'[]'::jsonb),
 'recentActivities',COALESCE((SELECT jsonb_agg(activity ORDER BY created_at DESC,kind,id DESC) FROM (SELECT * FROM activities ORDER BY created_at DESC,kind,id DESC LIMIT sqlc.arg(recent_limit)::integer) r),'[]'::jsonb)
)::jsonb AS overview
FROM ports p WHERE p.id=sqlc.arg(port_id) AND p.deleted_at IS NULL;

-- name: CountDashboards :one
SELECT count(*)::bigint
FROM dashboard d JOIN ports p ON p.id=d.port_id JOIN users u ON u.id=d.created_by
WHERE p.deleted_at IS NULL
 AND (d.created_by=sqlc.arg(user_id) OR EXISTS(SELECT 1 FROM port_default_dashboard_preferences dp WHERE dp.dashboard_id=d.id AND dp.port_id=d.port_id))
 AND (sqlc.arg(search_query)::text='' OR d.name ILIKE '%'||sqlc.arg(search_query)::text||'%')
 AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]),0)=0 OR d.port_id=ANY(sqlc.arg(port_ids)::bigint[]))
 AND (COALESCE(cardinality(sqlc.arg(creator_ids)::bigint[]),0)=0 OR d.created_by=ANY(sqlc.arg(creator_ids)::bigint[]))
 AND (sqlc.narg(my_preference)::boolean IS NULL OR EXISTS(SELECT 1 FROM user_dashboard_preferences up WHERE up.dashboard_id=d.id AND up.user_id=sqlc.arg(user_id))=sqlc.narg(my_preference)::boolean)
 AND (sqlc.narg(port_default)::boolean IS NULL OR EXISTS(SELECT 1 FROM port_default_dashboard_preferences dp WHERE dp.dashboard_id=d.id AND dp.port_id=d.port_id)=sqlc.narg(port_default)::boolean)
;
