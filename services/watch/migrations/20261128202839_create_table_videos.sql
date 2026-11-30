-- +goose Up
CREATE TABLE IF NOT EXISTS videos (
    id INTEGER PRIMARY KEY,
    title TEXT,
    description TEXT,
    views INTEGER,
    likes INTEGER
);

-- +goose Down
DROP TABLE IF EXISTS videos;
