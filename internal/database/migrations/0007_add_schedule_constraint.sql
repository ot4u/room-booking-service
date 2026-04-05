-- +goose Up
ALTER TABLE schedules
ADD CONSTRAINT valid_time_range CHECK (end_time > start_time);

-- +goose Down
ALTER TABLE schedules
DROP CONSTRAINT IF EXISTS valid_time_range;