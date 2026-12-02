-- name: GetUserByGitHubID :one
SELECT * FROM users
WHERE github_user_id = $1;

-- name: CreateUser :one
INSERT INTO users (github_user_id, github_login, email)
VALUES ($1, $2, $3)
RETURNING *;
