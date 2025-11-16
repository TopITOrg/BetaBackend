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

-- name: CheckExistsClID :one
SELECT COUNT(*) FROM clubs WHERE id = @id;

-- name: CreateClubJoinRequest :one
WITH inserted_club_join_request AS (
INSERT INTO club_join_requests (club_id, user_id, status)
VALUES (@club_id, @user_id, @status)
RETURNING *
)
SELECT
    icjr.id,
    icjr.club_id,
    clubs.name as club_name,
    icjr.user_id,
    users.full_name as user_name,
    icjr.status,
    icjr.created_at,
    icjr.updated_at,
    icjr.is_deleted
FROM inserted_club_join_request icjr
        JOIN users on icjr.user_id = users.id and users.is_deleted = false
        JOIN clubs on icjr.club_id = clubs.id and clubs.is_deleted = false
    LIMIT 1;

-- name: CheckExistsClubJoinRequest :one
SELECT COUNT(*) FROM club_join_requests WHERE club_id = @club_id AND user_id = @user_id;