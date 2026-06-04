-- +goose Up
CREATE TABLE IF NOT EXISTS rooms (
                                     id UUID PRIMARY KEY,
                                     name VARCHAR(255) NOT NULL,
    description TEXT,
    capacity INTEGER,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
    );

-- +goose Down
DROP TABLE IF EXISTS rooms;