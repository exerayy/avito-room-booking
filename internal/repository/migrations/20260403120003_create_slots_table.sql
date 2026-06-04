-- +goose Up
CREATE TABLE IF NOT EXISTS slots (
                                     id UUID PRIMARY KEY,
                                     room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    UNIQUE(room_id, start_time)
    );

CREATE INDEX IF NOT EXISTS idx_slots_room_start ON slots(room_id, start_time);
CREATE INDEX IF NOT EXISTS idx_slots_start ON slots(start_time);

-- +goose Down
DROP INDEX IF EXISTS idx_slots_room_start;
DROP INDEX IF EXISTS idx_slots_start;
DROP TABLE IF EXISTS slots;