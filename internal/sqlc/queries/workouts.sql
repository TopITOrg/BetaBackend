-- name: GetWorkoutByID :one
SELECT w.id,
       w.club_id,
       c.name as club_name,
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


-- name: GetWorkoutsByUserID :many
SELECT w.id,
       w.club_id,
       c.name as club_name,
       w.start_date,
       w.end_date,
       w.cancelled,
       w.created_at,
       w.updated_at
FROM workouts w
         JOIN clubs c ON w.club_id = c.id
         JOIN club_join_requests cjr ON c.id = cjr.club_id
WHERE cjr.user_id = @user_id
  AND cjr.status = 'approved'
  AND w.is_deleted = false
  AND c.is_deleted = false
  AND cjr.is_deleted = false
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR w.start_date >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR w.start_date <= sqlc.narg('date_to'))
  AND (sqlc.narg('cancelled')::boolean IS NULL OR w.cancelled = sqlc.narg('cancelled'))
ORDER BY w.start_date DESC
LIMIT sqlc.narg('limit_value') OFFSET sqlc.narg('offset_value');


-- name: CheckUserClubTrainer :one
SELECT EXISTS(SELECT 1
              FROM clubs
              WHERE id = $1
                AND teacher_id = $2) AS is_trainer;

-- name: CheckUserClubMember :one
SELECT EXISTS(SELECT 1
              FROM club_join_requests
              WHERE club_id = $1
                AND user_id = $2
                AND status = 'approved') AS is_member;

-- name: GetUserClub :one
SELECT club_id
FROM club_join_requests
WHERE user_id = $1
  AND status = 'approved'
  AND is_deleted = false
LIMIT 1;