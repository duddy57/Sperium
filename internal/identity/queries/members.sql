-- name: AddMember :one
INSERT INTO members (tenant_id, email, role)
VALUES($1, $2, $3)
RETURNING id;

-- name: ListMembers :many
SELECT id, email, role, created_at FROM members
WHERE tenant_id = $1
ORDER BY created_at;
