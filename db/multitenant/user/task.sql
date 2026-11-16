CREATE TYPE task_status AS ENUM ('pending', 'ongoing', 'completed', 'incomplete');

CREATE TABLE tasks
(
    id          bigserial PRIMARY KEY,
    user_id     bigint      NOT NULL REFERENCES users (id),
    port_id     bigint      NOT NULL REFERENCES ports (id),
    name        text        NOT NULL,
    description text        NOT NULL,
    start_at    timestamptz,
    end_at      timestamptz NOT NULL,
    created_by  bigint      NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at  timestamptz
);

CREATE TABLE task_logs
(
    id          bigserial PRIMARY KEY,
    task_id     bigint      NOT NULL REFERENCES tasks (id),
    status      task_status NOT NULL,
    description text        NOT NULL,
    remarks     text,
    created_by  bigint      NOT NULL REFERENCES users (id),
    created_at  timestamptz NOT NULL DEFAULT current_timestamp
);

-- name: GetTaskById :one
SELECT *
FROM tasks
WHERE id = $1;

-- Total records matching the task-list filters.
-- name: CountTasks :one
SELECT COUNT(*)::bigint
FROM tasks t
         JOIN users assigned_user ON assigned_user.id = t.user_id
         JOIN ports p ON p.id = t.port_id
         JOIN users creator ON creator.id = t.created_by
         JOIN LATERAL (
    SELECT tl.status
    FROM task_logs tl
    WHERE tl.task_id = t.id
    ORDER BY tl.created_at DESC, tl.id DESC
    LIMIT 1
    ) latest_log ON TRUE
WHERE (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       t.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(latest_statuses)::task_status[]), 0) = 0 OR
       latest_log.status = ANY (sqlc.arg(latest_statuses)::task_status[]))
  AND (COALESCE(cardinality(sqlc.arg(assigned_user_ids)::bigint[]), 0) = 0 OR
       t.user_id = ANY (sqlc.arg(assigned_user_ids)::bigint[]))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', t.name, t.description, p.name, assigned_user.username, creator.username)
           ILIKE '%' || sqlc.arg(search_query)::text || '%');

-- Task list data. The latest status is derived from the newest task log.
-- name: ListTasks :many
SELECT t.id,
       t.user_id AS assigned_user_id,
       assigned_user.username AS assigned_user_username,
       t.port_id,
       p.name AS port_name,
       t.name,
       t.description,
       t.start_at,
       t.end_at,
       t.created_by,
       creator.username AS created_by_username,
       t.created_at,
       latest_log.status AS latest_status
FROM tasks t
         JOIN users assigned_user ON assigned_user.id = t.user_id
         JOIN ports p ON p.id = t.port_id
         JOIN users creator ON creator.id = t.created_by
         JOIN LATERAL (
    SELECT tl.status
    FROM task_logs tl
    WHERE tl.task_id = t.id
    ORDER BY tl.created_at DESC, tl.id DESC
    LIMIT 1
    ) latest_log ON TRUE
WHERE (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       t.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(latest_statuses)::task_status[]), 0) = 0 OR
       latest_log.status = ANY (sqlc.arg(latest_statuses)::task_status[]))
  AND (COALESCE(cardinality(sqlc.arg(assigned_user_ids)::bigint[]), 0) = 0 OR
       t.user_id = ANY (sqlc.arg(assigned_user_ids)::bigint[]))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', t.name, t.description, p.name, assigned_user.username, creator.username)
           ILIKE '%' || sqlc.arg(search_query)::text || '%')
ORDER BY t.id DESC
LIMIT sqlc.arg(result_limit)::integer
OFFSET sqlc.arg(result_offset)::bigint;

-- name: GetTaskSummary :one
SELECT t.id,
       t.user_id AS assigned_user_id,
       assigned_user.username AS assigned_user_username,
       t.port_id,
       p.name AS port_name,
       t.name,
       t.description,
       t.start_at,
       t.end_at,
       t.created_by,
       creator.username AS created_by_username,
       t.created_at
FROM tasks t
         JOIN users assigned_user ON assigned_user.id = t.user_id
         JOIN ports p ON p.id = t.port_id
         JOIN users creator ON creator.id = t.created_by
WHERE t.id = $1;

-- name: ListTaskLogs :many
SELECT tl.id,
       tl.task_id,
       tl.status,
       tl.description,
       tl.remarks,
       tl.created_by,
       creator.username AS created_by_username,
       tl.created_at
FROM task_logs tl
         JOIN users creator ON creator.id = tl.created_by
WHERE tl.task_id = $1
ORDER BY tl.created_at DESC, tl.id DESC;

-- name: TaskReferencesExist :one
SELECT EXISTS(
           SELECT 1
           FROM users
           WHERE users.id = sqlc.arg(assigned_user_id)
       ) AS assigned_user_exists,
       EXISTS(
           SELECT 1
           FROM ports
           WHERE ports.id = sqlc.arg(port_id)
       ) AS port_exists;

-- name: CreateTask :one
INSERT INTO tasks (user_id, port_id, name, description, start_at, end_at, created_by)
VALUES (sqlc.arg(assigned_user_id),
        sqlc.arg(port_id),
        sqlc.arg(name),
        sqlc.arg(description),
        sqlc.narg(start_at),
        sqlc.arg(end_at),
        sqlc.arg(created_by))
RETURNING id;

-- name: CreateTaskLog :one
INSERT INTO task_logs (task_id, status, description, remarks, created_by)
VALUES (sqlc.arg(task_id),
        sqlc.arg(status),
        sqlc.arg(description),
        sqlc.narg(remarks),
        sqlc.arg(created_by))
RETURNING id;

-- name: TaskAssigneeExists :one
SELECT EXISTS(
           SELECT 1
           FROM users
           WHERE users.id = sqlc.arg(assigned_user_id)
       );

-- name: TaskPortExists :one
SELECT EXISTS(
           SELECT 1
           FROM ports
           WHERE ports.id = sqlc.arg(port_id)
       );

-- Updates only fields explicitly supplied by UpdateTask.
-- name: UpdateTask :execrows
UPDATE tasks
SET user_id = CASE
                  WHEN sqlc.arg(update_assigned_user)::boolean
                      THEN sqlc.arg(assigned_user_id)::bigint
                  ELSE user_id
    END,
    port_id = CASE
                  WHEN sqlc.arg(update_port)::boolean
                      THEN sqlc.arg(port_id)::bigint
                  ELSE port_id
        END,
    name = CASE
               WHEN sqlc.arg(update_name)::boolean
                   THEN sqlc.arg(name)::text
               ELSE name
        END,
    description = CASE
                      WHEN sqlc.arg(update_description)::boolean
                          THEN sqlc.arg(description)::text
                      ELSE description
        END,
    start_at = CASE
                   WHEN sqlc.arg(update_start_at)::boolean
                       THEN sqlc.narg(start_at)::timestamptz
                   ELSE start_at
        END,
    end_at = CASE
                 WHEN sqlc.arg(update_end_at)::boolean
                     THEN sqlc.arg(end_at)::timestamptz
                 ELSE end_at
        END
WHERE id = sqlc.arg(task_id);

-- Assigns one or more existing tasks to one staff member.
-- name: AssignTasks :many
UPDATE tasks
SET user_id = sqlc.arg(assigned_user_id)
WHERE id = ANY (sqlc.arg(task_ids)::bigint[])
RETURNING id;

-- Calendar data for tasks that overlap the requested half-open date range.
-- name: ListTaskCalendar :many
SELECT t.id,
       t.user_id AS assigned_user_id,
       assigned_user.username AS assigned_user_username,
       t.port_id,
       p.name AS port_name,
       t.name,
       t.description,
       t.start_at,
       t.end_at,
       t.created_by,
       creator.username AS created_by_username,
       t.created_at,
       latest_log.status AS latest_status
FROM tasks t
         JOIN users assigned_user ON assigned_user.id = t.user_id
         JOIN ports p ON p.id = t.port_id
         JOIN users creator ON creator.id = t.created_by
         JOIN LATERAL (
    SELECT tl.status
    FROM task_logs tl
    WHERE tl.task_id = t.id
    ORDER BY tl.created_at DESC, tl.id DESC
    LIMIT 1
    ) latest_log ON TRUE
WHERE COALESCE(t.start_at, t.end_at) < sqlc.arg(range_end)::timestamptz
  AND t.end_at >= sqlc.arg(range_start)::timestamptz
  AND (COALESCE(cardinality(sqlc.arg(port_ids)::bigint[]), 0) = 0 OR
       t.port_id = ANY (sqlc.arg(port_ids)::bigint[]))
  AND (COALESCE(cardinality(sqlc.arg(latest_statuses)::task_status[]), 0) = 0 OR
       latest_log.status = ANY (sqlc.arg(latest_statuses)::task_status[]))
  AND (COALESCE(cardinality(sqlc.arg(assigned_user_ids)::bigint[]), 0) = 0 OR
       t.user_id = ANY (sqlc.arg(assigned_user_ids)::bigint[]))
  AND (sqlc.arg(search_query)::text = '' OR
       concat_ws(' ', t.name, t.description, p.name, assigned_user.username, creator.username)
           ILIKE '%' || sqlc.arg(search_query)::text || '%')
ORDER BY t.end_at, t.id;
