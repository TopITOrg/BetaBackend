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

-- name: GetClubJoinRequests :many
SELECT
    cjr.id,
    cjr.club_id,
    clubs.name as club_name,
    cjr.user_id,
    users.full_name as user_name,
    users.email as user_email,
    users.social_network_link as user_snl,
    users.phone_number as user_phone,
    COALESCE((groups.prefix || '-' || extract(YEAR FROM age(now(), (groups.enrollment_year::text || '-09-01 00:00:00')::timestamptz)) + 1 || lpad(groups.group_number::text, 2, '0') || group_types.name || '-' || substring(enrollment_year::text FROM 3 FOR 2)), '')::text as group_name,
    cjr.status,
    cjr.created_at,
    cjr.updated_at
FROM club_join_requests cjr
         INNER JOIN users ON cjr.user_id = users.id AND users.is_deleted = false
         INNER JOIN clubs ON cjr.club_id = clubs.id AND clubs.is_deleted = false
         LEFT JOIN groups on users.group_id = groups.id AND groups.is_deleted = false
         LEFT JOIN group_types on groups.group_type_id = group_types.id and group_types.is_deleted = false
WHERE cjr.is_deleted = false AND
    (
        cjr.id = @id OR
        cjr.club_id = @club_id OR
        cjr.user_id = @user_id OR
        (@id = 0 AND @club_id = 0 AND @user_id = 0)
    ) AND
    ((clubs.name LIKE '%' || COALESCE(@club_name, '') || '%' OR @club_name IS NULL) AND
    (users.full_name LIKE '%' || COALESCE(@user_name, '') || '%' or @user_name IS NULL) AND
    (cjr.status LIKE '%' || COALESCE(@status, '') || '%' or @status IS NULL))
    ORDER BY cjr.id
    LIMIT sqlc.narg('limit')
    OFFSET sqlc.narg('offset') ;

-- name: CheckExistsClubJoinRequestByID :one
SELECT COUNT(*) FROM club_join_requests WHERE id = @id;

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
    (
        SELECT COUNT(*)
        FROM club_join_requests cjr
        WHERE cjr.club_id = c.id
          AND cjr.status = 'approved'
          AND cjr.is_deleted = false
    )::integer as taken_places,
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

-- name: GetClubs :many
SELECT
    clubs.id,
    clubs.name,
    clubs.description,
    clubs.sport_type_id,
    sport_types.name::text as sport_type,
    clubs.teacher_id,
    users.full_name::text as teacher,
    clubs.total_places,
    (
        SELECT COUNT(*)
        FROM club_join_requests cjr
        WHERE cjr.club_id = clubs.id
          AND cjr.status = 'approved'
          AND cjr.is_deleted = false
    )::integer as taken_places,
    clubs.place,
    clubs.education_level_id,
    education_levels.name::text as education_level,
    clubs.required_workout_per_week,
    clubs.created_at,
    clubs.updated_at
FROM clubs
         JOIN users ON clubs.teacher_id = users.id AND users.is_deleted = false
         JOIN sport_types ON clubs.sport_type_id = sport_types.id and sport_types.is_deleted = false
         JOIN education_levels ON clubs.education_level_id = education_levels.id and education_levels.is_deleted = false
WHERE clubs.is_deleted = false AND
    (clubs.name LIKE '%' || @name || '%' OR @name IS NULL) AND
    (clubs.place LIKE '%' || @place || '%' OR @place IS NULL) AND
    (sport_types.name LIKE '%' || @sport_type || '%' or @sport_type IS NULL) AND
    (users.full_name LIKE '%' || @teacher || '%' or @teacher IS NULL) AND
    (education_levels.name LIKE '%' || @education_level || '%' or @education_level IS NULL)
ORDER BY clubs.id
    LIMIT sqlc.narg('limit')
OFFSET sqlc.narg('offset');

-- name: CheckTeacherIdExists :one
SELECT COUNT(*) FROM users WHERE id = sqlc.narg('id');

-- name: CheckEducationLevelIdExists :one
SELECT COUNT(*) FROM education_levels WHERE id = sqlc.narg('id');

-- name: CheckSportTypeIdExists :one
SELECT COUNT(*) FROM sport_types WHERE id = sqlc.narg('id');
