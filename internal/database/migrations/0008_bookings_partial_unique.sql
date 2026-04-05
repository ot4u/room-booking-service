-- +goose Up
ALTER TABLE bookings DROP CONSTRAINT IF EXISTS bookings_slot_id_key;

CREATE UNIQUE INDEX idx_bookings_one_active_per_slot
    ON bookings (slot_id)
    WHERE status = 'active';

-- +goose Down
DROP INDEX IF EXISTS idx_bookings_one_active_per_slot;

ALTER TABLE bookings
    ADD CONSTRAINT bookings_slot_id_key UNIQUE (slot_id);
