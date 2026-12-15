-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXISTS videos(id INTEGER PRIMARY KEY, title TEXT, description TEXT, path TEXT, views INTEGER, likes INTEGER, videoURL TEXT);
-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS videos;