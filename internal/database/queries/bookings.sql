-- name: CreateBooking :one
INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
VALUES ($1, $2, $3, 'active', $4)
RETURNING id, slot_id, user_id, status, conference_link, created_at;

-- name: UpdateBookingConferenceLink :one
UPDATE bookings
SET conference_link = $2
WHERE id = $1
RETURNING id, slot_id, user_id, status, conference_link, created_at;

-- name: GetBookingByID :one
SELECT id, slot_id, user_id, status, conference_link, created_at
FROM bookings
WHERE id = $1;

-- name: GetBookingByIDForUpdate :one
SELECT id, slot_id, user_id, status, conference_link, created_at
FROM bookings
WHERE id = $1
FOR UPDATE;

-- name: CancelBooking :one
UPDATE bookings
SET status = 'cancelled'
WHERE id = $1
RETURNING id, slot_id, user_id, status, conference_link, created_at;

-- name: ListBookingsPaginated :many
SELECT id, slot_id, user_id, status, conference_link, created_at
FROM bookings
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountBookings :one
SELECT COUNT(*) FROM bookings;

-- name: ListUserFutureBookings :many
SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
FROM bookings b
JOIN slots s ON s.id = b.slot_id
WHERE b.user_id = $1
  AND b.status = 'active'
  AND s.start_time >= NOW()
ORDER BY s.start_time;
