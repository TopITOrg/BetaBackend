-- name: UpdateWorkout :one
UPDATE workouts
SET
    start_date = COALESCE(sqlc.narg('start_date'), start_date),
    end_date = COALESCE(sqlc.narg('end_date'), end_date),
    cancelled = COALESCE(sqlc.narg('cancelled'), cancelled),
    created_at = NOW(),
    updated_at = NOW()
WHERE id = @id AND is_deleted = false
RETURNING id, club_id, start_date, end_date, cancelled, created_at, updated_at;