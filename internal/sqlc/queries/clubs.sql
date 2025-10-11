-- name: CreateClub :one
INSERT INTO clubs
(name, description, sport_type_id, teacher_id, total_places, place, education_level_id, required_workout_per_week)
VALUES
    (@name, @description, @sport_type_id, @teacher_id, @total_places, @place, @education_level_id, @required_workout_per_week)
    RETURNING *;

-- name: ModifyClubForResponse :one
SELECT
    clubs.id,
    clubs.name,
    clubs.description,
    sport_types.name::text as sport_type,
    users.full_name::text as teacher,
    clubs.total_places,
    clubs.place,
    education_levels.name::text as education_level,
    clubs.required_workout_per_week,
    clubs.created_at,
    clubs.updated_at,
    clubs.is_deleted
FROM clubs
        LEFT JOIN users on clubs.teacher_id = users.id AND users.is_deleted = false
        LEFT JOIN sport_types on clubs.sport_type_id = sport_types.id and sport_types.is_deleted = false
        LEFT JOIN education_levels on clubs.education_level_id = education_levels.id and education_levels.is_deleted = false
WHERE clubs.id = @id
    LIMIT 1;