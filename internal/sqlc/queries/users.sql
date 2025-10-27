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
    (groups.prefix || '-' || extract(YEAR FROM age(now(), (groups.enrollment_year::text || '-09-01 00:00:00')::timestamptz)) + 1 || lpad(groups.group_number::text, 2, '0') || group_types.name || '-' || substring(enrollment_year::text FROM 3 FOR 2))::text as group_name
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
    (groups.prefix || '-' || extract(YEAR FROM age(now(), (groups.enrollment_year::text || '-09-01 00:00:00')::timestamptz)) + 1 || lpad(groups.group_number::text, 2, '0') || group_types.name || '-' || substring(enrollment_year::text FROM 3 FOR 2))::text as group_name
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


-- name: UpdateUser :one
WITH updated_user AS (
    UPDATE users
        SET
            full_name = COALESCE(@full_name, full_name),
            social_network_link = COALESCE(@social_network_link, social_network_link),
            phone_number = COALESCE(@phone_number, phone_number),
            email = COALESCE(@email, email),
            birth_date = COALESCE(@birth_date, birth_date),
            role = COALESCE(@role, role),
            password = COALESCE(@password, password),
            group_id = COALESCE(@group_id, group_id),
            updated_at = NOW()
        WHERE id = @id
        RETURNING *
)
SELECT
    u.id,
    u.full_name,
    u.social_network_link,
    u.phone_number,
    u.email,
    u.birth_date,
    u.role,
    u.password,
    u.group_id,
    u.created_at,
    u.updated_at,
    u.is_deleted,
    COALESCE(
            (g.prefix || '-' ||
             EXTRACT(YEAR FROM AGE(NOW(), (g.enrollment_year::text || '-09-01 00:00:00')::timestamptz)) + 1 ||
             LPAD(g.group_number::text, 2, '0') ||
             gt.name ||
             '-' ||
             SUBSTRING(g.enrollment_year::text FROM 3 FOR 2)
                )::text,
            ''
    ) as group_name
FROM updated_user u
         LEFT JOIN groups g ON u.group_id = g.id AND g.is_deleted = false
         LEFT JOIN group_types gt ON g.group_type_id = gt.id AND gt.is_deleted = false;