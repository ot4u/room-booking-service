-- name: CreateSchedule :one
INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetScheduleByRoomID :one
SELECT * FROM schedules
WHERE room_id = $1;