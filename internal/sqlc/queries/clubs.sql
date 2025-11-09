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

-- name: SDeleteClub :exec
UPDATE clubs
SET is_deleted = true, updated_at = now()
WHERE id = @id AND is_deleted = false;

-- name: GetTeacherByClubID :one
SELECT
    c.teacher_id
FROM clubs c
WHERE c.id = @id AND c.is_deleted = false
    LIMIT 1;