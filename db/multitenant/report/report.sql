-- Reports read the authenticated tenant schema; no persistent report tables.
-- name: GenerateOperationalReport :one
WITH movements AS (SELECT 1::integer AS movement_type, m.shipping_label_id AS id, m.vessel_id, m.remarks, m.created_at
    FROM onloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id
    WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
      AND m.created_at >= sqlc.arg(range_start)::timestamptz AND m.created_at < sqlc.arg(range_end)::timestamptz
    UNION ALL
    SELECT 2::integer, m.shipping_label_id, m.vessel_id, m.remarks, m.created_at
    FROM unloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id
    WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
      AND m.created_at >= sqlc.arg(range_start)::timestamptz AND m.created_at < sqlc.arg(range_end)::timestamptz),
report_tasks AS (
    SELECT COALESCE((SELECT l.status::text FROM task_logs l WHERE l.task_id=t.id ORDER BY l.created_at DESC, l.id DESC LIMIT 1), 'pending') AS status
    FROM tasks t WHERE t.deleted_at IS NULL
      AND t.created_at >= sqlc.arg(range_start)::timestamptz AND t.created_at < sqlc.arg(range_end)::timestamptz
), report_incidents AS (
    SELECT COALESCE((SELECT l.status::text FROM incident_logs l WHERE l.incident_id=i.id ORDER BY l.created_at DESC, l.id DESC LIMIT 1), 'open') AS status
    FROM incidents i WHERE i.deleted_at IS NULL
      AND i.created_at >= sqlc.arg(range_start)::timestamptz AND i.created_at < sqlc.arg(range_end)::timestamptz
), cargo_ids AS (
    SELECT item.cargo_id FROM onloading_list_items item JOIN movements m ON m.id=item.onloading_label_id AND m.movement_type=1
    UNION
    SELECT item.cargo_id FROM unloading_list_items item JOIN movements m ON m.id=item.unloading_label_id AND m.movement_type=2
)
SELECT (SELECT count(*) FROM cargo_ids JOIN cargos c ON c.id=cargo_ids.cargo_id WHERE c.deleted_at IS NULL)::bigint AS cargo_count,
       (SELECT count(*) FROM report_tasks)::bigint AS task_count,
       (SELECT count(*) FROM report_incidents)::bigint AS incident_count,
       (SELECT count(*) FROM movements)::bigint AS movement_count,
       (SELECT count(*) FROM report_tasks WHERE status='pending')::bigint AS pending_count,
       (SELECT count(*) FROM report_tasks WHERE status='ongoing')::bigint AS ongoing_count,
       (SELECT count(*) FROM report_tasks WHERE status='completed')::bigint AS completed_count,
       (SELECT count(*) FROM report_tasks WHERE status='incomplete')::bigint AS incomplete_count,
       (SELECT count(*) FROM report_incidents WHERE status='open')::bigint AS open_count,
       (SELECT count(*) FROM report_incidents WHERE status='investigating')::bigint AS investigating_count,
       (SELECT count(*) FROM report_incidents WHERE status='resolving')::bigint AS resolving_count,
       (SELECT count(*) FROM report_incidents WHERE status='resolved')::bigint AS resolved_count,
       (SELECT count(*) FROM report_incidents WHERE status='not_planned')::bigint AS not_planned_count,
       (SELECT count(*) FROM movements WHERE movement_type=1)::bigint AS onloading_count,
       (SELECT count(*) FROM movements WHERE movement_type=2)::bigint AS unloading_count;

-- name: CountOperationalRecords :one
WITH movements AS (SELECT 1::integer AS movement_type, m.shipping_label_id AS id, m.vessel_id, m.remarks, m.created_at
    FROM onloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id
    WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
      AND m.created_at >= sqlc.arg(range_start)::timestamptz AND m.created_at < sqlc.arg(range_end)::timestamptz
    UNION ALL
    SELECT 2::integer, m.shipping_label_id, m.vessel_id, m.remarks, m.created_at
    FROM unloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id
    WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
      AND m.created_at >= sqlc.arg(range_start)::timestamptz AND m.created_at < sqlc.arg(range_end)::timestamptz),
records AS (
    SELECT 1::integer AS record_type, m.movement_type, m.id, m.created_at FROM movements m
    UNION ALL
    SELECT 2::integer, 0::integer, t.id, t.created_at FROM tasks t
    WHERE t.deleted_at IS NULL AND t.created_at >= sqlc.arg(range_start)::timestamptz AND t.created_at < sqlc.arg(range_end)::timestamptz
    UNION ALL
    SELECT 3::integer, 0::integer, i.id, i.created_at FROM incidents i
    WHERE i.deleted_at IS NULL AND i.created_at >= sqlc.arg(range_start)::timestamptz AND i.created_at < sqlc.arg(range_end)::timestamptz
), filtered AS (
    SELECT * FROM records WHERE cardinality(sqlc.arg(record_types)::integer[]) = 0
       OR record_type = ANY(sqlc.arg(record_types)::integer[])
)
SELECT count(*)::bigint FROM filtered;

-- name: ListOperationalRecords :many
WITH movements AS (SELECT 1::integer AS movement_type, m.shipping_label_id AS id, m.vessel_id, m.remarks, m.created_at
    FROM onloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id
    WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
      AND m.created_at >= sqlc.arg(range_start)::timestamptz AND m.created_at < sqlc.arg(range_end)::timestamptz
    UNION ALL
    SELECT 2::integer, m.shipping_label_id, m.vessel_id, m.remarks, m.created_at
    FROM unloading_labels m JOIN shipping_labels s ON s.id=m.shipping_label_id
    WHERE m.deleted_at IS NULL AND s.deleted_at IS NULL
      AND m.created_at >= sqlc.arg(range_start)::timestamptz AND m.created_at < sqlc.arg(range_end)::timestamptz),
records AS (
    SELECT 1::integer AS record_type, m.movement_type, m.id, m.created_at FROM movements m
    UNION ALL
    SELECT 2::integer, 0::integer, t.id, t.created_at FROM tasks t
    WHERE t.deleted_at IS NULL AND t.created_at >= sqlc.arg(range_start)::timestamptz AND t.created_at < sqlc.arg(range_end)::timestamptz
    UNION ALL
    SELECT 3::integer, 0::integer, i.id, i.created_at FROM incidents i
    WHERE i.deleted_at IS NULL AND i.created_at >= sqlc.arg(range_start)::timestamptz AND i.created_at < sqlc.arg(range_end)::timestamptz
), filtered AS (
    SELECT * FROM records WHERE cardinality(sqlc.arg(record_types)::integer[]) = 0
       OR record_type = ANY(sqlc.arg(record_types)::integer[])
),
page AS (
    SELECT * FROM filtered ORDER BY created_at DESC, record_type, movement_type, id DESC
    LIMIT sqlc.arg(result_limit)::integer OFFSET sqlc.arg(result_offset)::bigint
)
SELECT r.record_type, r.movement_type, r.id, r.created_at,
       COALESCE(t.name, '')::text AS name,
       COALESCE(t.description, i.description, '')::text AS description,
       COALESCE(t.port_id, i.port_id, 0)::bigint AS port_id,
       COALESCE(p.name, '')::text AS port_name,
       COALESCE(t.created_by, i.created_by, 0)::bigint AS created_by,
       COALESCE(u.username, '')::text AS created_by_username,
       COALESCE(t.user_id, 0)::bigint AS assigned_user_id,
       COALESCE(assignee.username, '')::text AS assigned_user_username,
       t.start_at, t.end_at,
       COALESCE(i.berth_id, 0)::bigint AS berth_id, COALESCE(b.name, '')::text AS berth_name,
       COALESCE(i.wharf_id, 0)::bigint AS wharf_id, COALESCE(w.name, '')::text AS wharf_name,
       COALESCE(i.terminal_id, 0)::bigint AS terminal_id, COALESCE(term.name, '')::text AS terminal_name,
       COALESCE(m.vessel_id, 0)::bigint AS vessel_id, COALESCE(v.name, '')::text AS vessel_name,
       m.remarks,
       CASE WHEN r.record_type=2 THEN COALESCE((SELECT l.status::text FROM task_logs l WHERE l.task_id=t.id ORDER BY l.created_at DESC, l.id DESC LIMIT 1), 'pending')
            WHEN r.record_type=3 THEN COALESCE((SELECT l.status::text FROM incident_logs l WHERE l.incident_id=i.id ORDER BY l.created_at DESC, l.id DESC LIMIT 1), 'open')
            ELSE '' END::text AS latest_status,
       CASE WHEN r.record_type=3 THEN (SELECT count(*) FROM incident_log_images img JOIN incident_logs l ON l.id=img.incident_log_id WHERE l.incident_id=i.id)
            WHEN r.movement_type=1 THEN (SELECT count(*) FROM onloading_list_item_images img JOIN onloading_list_items item ON item.id=img.onloading_list_item_id JOIN cargos c ON c.id=item.cargo_id WHERE item.onloading_label_id=m.id AND c.deleted_at IS NULL)
            WHEN r.movement_type=2 THEN (SELECT count(*) FROM unloading_list_item_images img JOIN unloading_list_items item ON item.id=img.unloading_list_item_id JOIN cargos c ON c.id=item.cargo_id WHERE item.unloading_label_id=m.id AND c.deleted_at IS NULL)
            ELSE 0 END::bigint AS evidence_count
FROM page r
LEFT JOIN tasks t ON r.record_type=2 AND t.id=r.id
LEFT JOIN incidents i ON r.record_type=3 AND i.id=r.id
LEFT JOIN movements m ON r.record_type=1 AND m.id=r.id AND m.movement_type=r.movement_type
LEFT JOIN ports p ON p.id=COALESCE(t.port_id,i.port_id)
LEFT JOIN users u ON u.id=COALESCE(t.created_by,i.created_by)
LEFT JOIN users assignee ON assignee.id=t.user_id
LEFT JOIN berths b ON b.id=i.berth_id
LEFT JOIN wharfs w ON w.id=i.wharf_id
LEFT JOIN terminals term ON term.id=i.terminal_id
LEFT JOIN vessels v ON v.id=m.vessel_id
ORDER BY r.created_at DESC, r.record_type, r.movement_type, r.id DESC;

-- name: ListReportMovementCargos :many
SELECT 1::integer AS movement_type, item.onloading_label_id AS movement_id, c.id AS cargo_id, c.name AS cargo_name
FROM onloading_list_items item JOIN cargos c ON c.id=item.cargo_id
WHERE item.onloading_label_id=ANY(sqlc.arg(onloading_ids)::bigint[]) AND c.deleted_at IS NULL
UNION ALL
SELECT 2::integer, item.unloading_label_id, c.id, c.name
FROM unloading_list_items item JOIN cargos c ON c.id=item.cargo_id
WHERE item.unloading_label_id=ANY(sqlc.arg(unloading_ids)::bigint[]) AND c.deleted_at IS NULL
ORDER BY movement_type, movement_id, cargo_id;
