-- +goose Up
CREATE INDEX idx_slots_room_start
    ON slots(room_id, start_time);

CREATE INDEX idx_bookings_user
    ON bookings(user_id);

CREATE INDEX idx_bookings_status
    ON bookings(status);

-- +goose Down
DROP INDEX IF EXISTS idx_bookings_status;
DROP INDEX IF EXISTS idx_bookings_user;
DROP INDEX IF EXISTS idx_slots_room_start;