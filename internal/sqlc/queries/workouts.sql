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
WHERE w.id = @id AND w.is_deleted = false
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
WHERE w.club_id = sqlc.narg('club_id') AND w.is_deleted = false
ORDER BY w.start_date
LIMIT sqlc.narg('limit')
    OFFSET sqlc.narg('offset');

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