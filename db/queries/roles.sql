-- name: ListRolesByCodes :many
SELECT *
FROM roles
WHERE code = ANY (sqlc.arg (codes)::text[]);

-- name: ListRoles :many
SELECT *
FROM roles
ORDER BY code;
