-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXISTS channel_video(id INTEGER PRIMARY KEY, channel_id INTEGER, video_id INTEGER);
-- +goose Down
SELECT 'down SQL query';
DROP TABLE IF EXISTS channel_videos;