-- name: GetWorkoutByID :one
SELECT w.id,
       w.club_id,
       c.name as club_name,
       c.teacher_id,
       w.start_date,
       w.end_date,
       w.cancelled,
       w.created_at,
       w.updated_at
FROM workouts w
         JOIN clubs c ON w.club_id = c.id
WHERE w.id = $1
  AND w.is_deleted = false
LIMIT 1;

-- name: UpdateWorkout :one
UPDATE workouts
SET start_date = COALESCE(sqlc.narg('start_date'), start_date),
    end_date   = COALESCE(sqlc.narg('end_date'), end_date),
    cancelled  = COALESCE(sqlc.narg('cancelled'), cancelled),
    updated_at = NOW()
WHERE workouts.id = @id
  AND is_deleted = false
RETURNING
    id,
    club_id,
    (SELECT name FROM clubs WHERE id = club_id) as club_name,
    start_date,
    end_date,
    cancelled,
    created_at,
    updated_at;


-- name: CheckUserClubMember :one
SELECT EXISTS(SELECT 1
              FROM club_join_requests
              WHERE club_id = $1
                AND user_id = $2
                AND status = 'approved') AS is_member;
-- name: CreateWorkout :one
WITH inserted_workout AS (
    INSERT INTO workouts (club_id, start_date, end_date, created_at, updated_at)
        VALUES ($1, $2, $3, NOW(), NOW())
        RETURNING id, club_id, start_date, end_date, created_at, updated_at
)
SELECT
    iw.id,
    iw.club_id,
    c.name as club_name,
    iw.start_date,
    iw.end_date,
    iw.created_at,
    iw.updated_at
FROM inserted_workout iw
         JOIN clubs c ON iw.club_id = c.id;
-- name: GetWorkoutByID :one
SELECT
    w.id,
    w.club_id,
    c.name as club_name,
    w.start_date,
    w.end_date,
    w.cancelled,
    w.created_at,
    w.updated_at
FROM workouts w
         JOIN clubs c ON w.club_id = c.id
WHERE w.id = $1 AND w.is_deleted = false
LIMIT 1;


-- name: GetWorkoutsByClubID :many
SELECT
    w.id,
    w.club_id,
    c.name as club_name,
    w.start_date,
    w.end_date,
    w.cancelled,
    w.created_at,
    w.updated_at
FROM workouts w
         JOIN clubs c ON w.club_id = c.id
WHERE (w.club_id = @club_id OR @club_id = 0)
  AND w.is_deleted = false
  AND w.start_date IS NOT NULL
  AND w.end_date IS NOT NULL
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR w.start_date >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR w.start_date <= sqlc.narg('date_to'))
  AND (sqlc.narg('cancelled')::boolean IS NULL OR w.cancelled = sqlc.narg('cancelled'))
ORDER BY w.start_date
LIMIT sqlc.narg('limit_value')
    OFFSET sqlc.narg('offset_value');


-- name: CheckUserClubTrainer :one
SELECT EXISTS(
    SELECT 1 FROM clubs
    WHERE id = $1 AND teacher_id = $2
) AS is_trainer;

-- name: CheckUserClubMember :one
SELECT EXISTS(
    SELECT 1 FROM club_join_requests
    WHERE club_id = $1 AND user_id = $2 AND status = 'approved'
) AS is_member;
