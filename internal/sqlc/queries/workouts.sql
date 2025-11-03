-- name: CreateWorkout :one
INSERT INTO workouts (club_id, start_date, end_date)
VALUES ($1, $2, $3)
RETURNING id, club_id, start_date, end_date, cancelled, created_at, updated_at;