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

-- name: UpdateWorkout :one
UPDATE workouts
SET
    start_date = COALESCE(sqlc.narg('start_date'), start_date),
    end_date = COALESCE(sqlc.narg('end_date'), end_date),
    cancelled = COALESCE(sqlc.narg('cancelled'), cancelled),
    updated_at = NOW()
WHERE id = @id AND is_deleted = false
RETURNING id, club_id, start_date, end_date, cancelled, created_at, updated_at;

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