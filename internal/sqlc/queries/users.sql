-- name: GetUserByEmail :one
SELECT
    users.id,
    users.full_name,
    users.social_network_link,
    users.phone_number,
    users.email,
    users.birth_date,
    users.role,
    users.password,
    users.created_at,
    users.updated_at,
    COALESCE((groups.prefix || '-' || extract(YEAR FROM age(now(), (groups.enrollment_year::text || '-09-01 00:00:00')::timestamptz)) + 1 || lpad(groups.group_number::text, 2, '0') || group_types.name || '-' || substring(enrollment_year::text FROM 3 FOR 2)), '')::text as group_name
FROM users
LEFT JOIN groups on users.group_id = groups.id AND groups.is_deleted = false
LEFT JOIN group_types on groups.group_type_id = group_types.id and group_types.is_deleted = false
WHERE users.email = @email
LIMIT 1;

-- name: GetUserById :one
SELECT
    users.id,
    users.full_name,
    users.social_network_link,
    users.phone_number,
    users.email,
    users.birth_date,
    users.role,
    users.password,
    users.created_at,
    users.updated_at,
    COALESCE((groups.prefix || '-' || extract(YEAR FROM age(now(), (groups.enrollment_year::text || '-09-01 00:00:00')::timestamptz)) + 1 || lpad(groups.group_number::text, 2, '0') || group_types.name || '-' || substring(enrollment_year::text FROM 3 FOR 2)), '')::text as group_name
FROM users
         LEFT JOIN groups on users.group_id = groups.id AND groups.is_deleted = false
         LEFT JOIN group_types on groups.group_type_id = group_types.id and group_types.is_deleted = false
WHERE users.id = @id
    LIMIT 1;

-- name: CreateUser :one
INSERT INTO users
(full_name, social_network_link, phone_number, email, birth_date, role, password, group_id)
VALUES
(@full_name, @social_network_link, @phone_number, @email, @birth_date, @role, @password, @group_id)
RETURNING *;

WITH inserted_user AS (
    INSERT INTO users(
        full_name, social_network_link, phone_number, email,
        birth_date, role, password, group_id
    )
    VALUES(
         @full_name, @social_network_link, @phone_number,
            @email, @birth_date, @role, @password, @group_id
    )
    RETURNING *
)
SELECT
    iu.id,
    iu.full_name,
    iu.social_network_link,
    iu.phone_number,
    iu.email,
    iu.birth_date,
    iu.role,
    iu.password,
    iu.created_at,
    iu.updated_at,
    iu.group_id,
    COALESCE((groups.prefix || '-' || extract(YEAR FROM age(now(), (groups.enrollment_year::text || '-09-01 00:00:00')::timestamptz)) + 1 || lpad(groups.group_number::text, 2, '0') || group_types.name || '-' || substring(enrollment_year::text FROM 3 FOR 2)), '')::text as group_name
FROM inserted_user iu
         LEFT JOIN groups on iu.group_id = groups.id AND groups.is_deleted = false
         LEFT JOIN group_types on groups.group_type_id = group_types.id and group_types.is_deleted = false
LIMIT 1;

-- name: CheckUExistByEmail :one
SELECT COUNT(*) FROM users WHERE email = @email;

-- name: CheckUExistBySNLink :one
SELECT COUNT(*) FROM users WHERE social_network_link = @social_network_link;

-- name: CheckUExistByPhoneNum :one
SELECT COUNT(*) FROM users WHERE phone_number = @phone_number;
