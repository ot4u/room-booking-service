-- name: CreateSession :exec
INSERT INTO sessions (user_id, token, expires_at)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, token) DO UPDATE
SET expires_at = EXCLUDED.expires_at;

-- name: HasSession :one
SELECT EXISTS(
    SELECT 1
    FROM sessions
    WHERE user_id = $1
      AND token = $2
      AND expires_at > NOW()
);
