-- +goose Up
CREATE TABLE IF NOT EXISTS schedules (
                                         id UUID PRIMARY KEY,
                                         room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    days_of_week INTEGER[] NOT NULL,
    start_time VARCHAR(5) NOT NULL,
    end_time VARCHAR(5) NOT NULL,
    UNIQUE(room_id)
    );

-- +goose Down
DROP TABLE IF EXISTS schedules;