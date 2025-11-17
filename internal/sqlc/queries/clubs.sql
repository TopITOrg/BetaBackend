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

-- name: UpdateClubJoinRequestStatus :one
WITH updated_request AS (
UPDATE club_join_requests AS cjr
SET
    status = @status,
    updated_at = CURRENT_TIMESTAMP
WHERE cjr.id = @id AND cjr.is_deleted = false
    RETURNING *
)
SELECT
    ur.id,
    ur.club_id,
    clubs.name as club_name,
    ur.user_id,
    users.full_name as user_name,
    ur.status,
    ur.created_at,
    ur.updated_at,
    ur.is_deleted
FROM updated_request ur
         INNER JOIN users ON ur.user_id = users.id AND users.is_deleted = false
         INNER JOIN clubs ON ur.club_id = clubs.id AND clubs.is_deleted = false
    LIMIT 1;

-- name: GetClubJoinRequest :one
SELECT
    cjr.id,
    cjr.club_id,
    clubs.name as club_name,
    cjr.user_id,
    users.full_name as user_name,
    cjr.status,
    cjr.created_at,
    cjr.updated_at,
    cjr.is_deleted
FROM club_join_requests cjr
         INNER JOIN users ON cjr.user_id = users.id AND users.is_deleted = false
         INNER JOIN clubs ON cjr.club_id = clubs.id AND clubs.is_deleted = false
WHERE cjr.id = @id AND cjr.is_deleted = false
    LIMIT 1;

-- name: CheckExistsClubJoinRequestByID :one
SELECT COUNT(*) FROM club_join_requests WHERE id = @id;