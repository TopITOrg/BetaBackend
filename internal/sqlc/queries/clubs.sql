-- name: CreateClub :one
WITH inserted_club AS (
    INSERT INTO clubs (
        name, description, sport_type_id, teacher_id, total_places,
        place, education_level_id, required_workout_per_week
    )
    VALUES (
        @name, @description, @sport_type_id, @teacher_id, @total_places,
        @place, @education_level_id, @required_workout_per_week
    )
    RETURNING *
)
SELECT
    ic.id,
    ic.name,
    ic.description,
    ic.sport_type_id,
    sport_types.name::text as sport_type,
    ic.teacher_id,
    users.full_name::text as teacher,
    ic.total_places,
    ic.place,
    ic.education_level_id,
    education_levels.name::text as education_level,
    ic.required_workout_per_week,
    ic.created_at,
    ic.updated_at,
    ic.is_deleted
FROM inserted_club ic
         LEFT JOIN users on ic.teacher_id = users.id AND users.is_deleted = false
         LEFT JOIN sport_types on ic.sport_type_id = sport_types.id and sport_types.is_deleted = false
         LEFT JOIN education_levels on ic.education_level_id = education_levels.id and education_levels.is_deleted = false
LIMIT 1;

-- name: CheckExistsClName :one
SELECT COUNT(*) FROM clubs WHERE name = @name;

-- name: GetClubJoinRequests :many
SELECT
    cjr.id,
    cjr.club_id,
    clubs.name as club_name,
    cjr.user_id,
    users.full_name as user_name,
    cjr.status,
    cjr.created_at,
    cjr.updated_at
FROM club_join_requests cjr
         INNER JOIN users ON cjr.user_id = users.id AND users.is_deleted = false
         INNER JOIN clubs ON cjr.club_id = clubs.id AND clubs.is_deleted = false
WHERE cjr.is_deleted = false AND
    (
        cjr.id = @id OR
        cjr.club_id = @club_id OR
        cjr.user_id = @user_id OR
        (@id = 0 AND @club_id = 0 AND @user_id = 0)
    ) AND
    ((clubs.name LIKE '%' || @club_name || '%' OR @club_name IS NULL) AND
    (users.full_name LIKE '%' || @user_name || '%' or @user_name IS NULL) AND
    (cjr.status LIKE '%' || @status || '%' or @status IS NULL))
    ORDER BY cjr.id
    LIMIT sqlc.narg('limit')
    OFFSET sqlc.narg('offset') ;