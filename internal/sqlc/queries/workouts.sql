-- name: GetWorkoutByID :one
SELECT
    w.id,
    w.club_id,
    w.start_date,
    w.end_date,
    w.cancelled,
    w.created_at,
    w.updated_at
FROM workouts w
WHERE w.id = @id AND w.is_deleted = false
LIMIT 1;

-- name: GetWorkoutsByClubID :many
SELECT
    w.id,
    w.club_id,
    w.start_date,
    w.end_date,
    w.cancelled,
    w.created_at,
    w.updated_at
FROM workouts w
WHERE w.club_id = sqlc.narg('club_id') AND w.is_deleted = false
ORDER BY w.start_date
LIMIT sqlc.narg('limit')
    OFFSET sqlc.narg('offset');