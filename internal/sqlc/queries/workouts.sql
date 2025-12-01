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