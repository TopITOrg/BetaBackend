-- name: ListApprovedClubJoinRequests :many
SELECT * FROM club_join_requests
WHERE club_id = $1
  AND status = 'approved'
  AND is_deleted = false;

-- Создание записи посещения
-- name: CreateWorkoutAttendee :one
INSERT INTO workout_attendees (workout_id, request_id)
VALUES ($1, $2)
RETURNING *;

-- Проверка существующей записи
-- name: GetAttendeeByWorkoutAndRequest :one
SELECT * FROM workout_attendees
WHERE workout_id = $1 AND request_id = $2 AND is_deleted = false;