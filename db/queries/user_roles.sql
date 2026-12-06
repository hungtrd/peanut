-- name: InsertUserRole :exec
INSERT INTO user_roles (user_id, role_id)
VALUES ($1, $2);

-- name: ListRoleCodesByUser :many
SELECT r.code
FROM user_roles ur
    JOIN roles r ON r.id = ur.role_id
WHERE ur.user_id = $1
ORDER BY r.code;

-- name: DeleteUserRoles :exec
DELETE FROM user_roles
WHERE user_id = $1;
