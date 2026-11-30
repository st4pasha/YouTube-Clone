-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXISTS channels(id INTEGER PRIMARY KEY, channel_name TEXT, followers INTEGER);

-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS channels;
