-- name: CreateRoom :one
INSERT INTO rooms (id, name, description, capacity)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListRooms :many
SELECT * FROM rooms
ORDER BY created_at DESC;

-- name: GetRoomByID :one
SELECT * FROM rooms
WHERE id = $1;