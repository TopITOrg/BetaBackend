-- name: UpdateClub :exec
UPDATE clubs
SET
    name = COALESCE(sqlc.narg('name'), name),
    description = COALESCE(sqlc.narg('description'), description),
    sport_type_id = COALESCE(sqlc.narg('sport_type_id'), sport_type_id),
    teacher_id = COALESCE(sqlc.narg('teacher_id'), teacher_id),
    total_places = COALESCE(sqlc.narg('total_places'), total_places),
    place = COALESCE(sqlc.narg('place'), place),
    education_level_id = COALESCE(sqlc.narg('education_level_id'), education_level_id),
    required_workout_per_week = COALESCE(sqlc.narg('required_workout_per_week'), required_workout_per_week),
    updated_at = NOW()
WHERE clubs.id = @id AND is_deleted = false;
-- name: GetClubByID :one
SELECT
    c.id,
    c.name,
    c.description,
    c.sport_type_id,
    sport_types.name::text as sport_type,
    c.teacher_id,
    users.full_name::text as teacher,
    c.total_places,
    c.place,
    c.education_level_id,
    education_levels.name::text as education_level,
    c.required_workout_per_week,
    c.created_at,
    c.updated_at,
    c.is_deleted
FROM clubs c
        JOIN users ON c.teacher_id = users.id AND users.is_deleted = false
        JOIN sport_types ON c.sport_type_id = sport_types.id and sport_types.is_deleted = false
        JOIN education_levels ON c.education_level_id = education_levels.id and education_levels.is_deleted = false
WHERE c.id = @id AND c.is_deleted = false
    LIMIT 1;

-- name: GetTeacherByClubID :one
SELECT
    c.teacher_id
FROM clubs c
WHERE c.id = @id AND c.is_deleted = false
LIMIT 1;