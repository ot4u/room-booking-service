-- name: BulkCreateSlots :exec
INSERT INTO slots (id, room_id, start_time, end_time)
SELECT
  unnest($1::uuid[]) AS id,
  unnest($2::uuid[]) AS room_id,
  unnest($3::timestamptz[]) AS start_time,
  unnest($4::timestamptz[]) AS end_time;

-- name: ListSlotsByRoomAndDate :many
SELECT s.id, s.room_id, s.start_time, s.end_time, s.created_at
FROM slots s
LEFT JOIN bookings b
  ON b.slot_id = s.id
  AND b.status = 'active'
WHERE s.room_id = $1
  AND s.start_time >= $2
  AND s.start_time < $3
  AND b.id IS NULL
ORDER BY s.start_time;

-- name: GetSlotByID :one
SELECT id, room_id, start_time, end_time, created_at
FROM slots
WHERE id = $1;

-- name: GetSlotByIDForUpdate :one
SELECT id, room_id, start_time, end_time, created_at
FROM slots
WHERE id = $1
FOR UPDATE;

-- name: HasActiveBookingForSlot :one
SELECT EXISTS(
  SELECT 1 FROM bookings
  WHERE slot_id = $1 AND status = 'active'
);
