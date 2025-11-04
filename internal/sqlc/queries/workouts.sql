-- name: CreateWorkout :one
INSERT INTO workouts (club_id, start_date, end_date, created_at, updated_at)
VALUES ($1, $2, $3, NOW(), NOW())
RETURNING id, club_id, start_date, end_date, cancelled, created_at, updated_at;