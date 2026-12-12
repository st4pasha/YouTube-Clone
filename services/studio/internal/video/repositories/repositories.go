package repositories

import (
	"database/sql"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/models"
)

func UploadsVideo(file multipart.File, fileName string, channelID int, video models.Video) (models.Video, error) {

	var path string = "internal/video/data/videos"
	var videoID int

	defer file.Close()

	filePath := filepath.Join(path, fileName)

	fileCreated, err := os.Create(filePath)

	if err != nil {
		return models.Video{}, err
	}

	defer fileCreated.Close()

	if _, err := io.Copy(fileCreated, file); err != nil {
		return models.Video{}, err
	}

	dbChannelVideo, err := getConnChannelVideo()

	if err != nil {
		return models.Video{}, err
	}

	db, err := getConn()

	if err != nil {
		return models.Video{}, err
	}

	q := `INSERT INTO videos(title, description, path, views, likes) VALUES (?, ?, ?, ?, ?) RETURNING id`

	err = db.QueryRow(q, video.Title, video.Description, filePath, 0, 0).Scan(&videoID)

	if err != nil {
		return models.Video{}, err
	}

	q = `INSERT INTO channel_video(channel_id, video_id) VALUES(?,?)`

	if _, err := dbChannelVideo.Exec(q, channelID, videoID); err != nil {
		return models.Video{}, err
	}

	return models.Video{ID: videoID, Title: video.Title, Description: video.Description}, nil
}

func LikeVideo(videoID int) error {
	db, err := getConn()

	if err != nil {
		return err
	}

	q := `UPDATE videos SET likes = likes + 1 WHERE id = ?`

	res, err := db.Exec(q, videoID)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func GetVideo(videoID int) (models.Video, error) {

	var video models.Video

	var videoPath string

	db, err := getConn()

	if err != nil {
		return models.Video{}, err
	}

	q := `SELECT * FROM videos WHERE id = ?`

	if err := db.QueryRow(q, videoID).Scan(&video.ID, &video.Title, &video.Description, &videoPath, &video.Views, &video.Likes); err != nil {
		return models.Video{}, err
	}

	q = `UPDATE videos SET views = views + 1 WHERE id = ?`

	if _, err := db.Exec(q, videoID); err != nil {
		return models.Video{}, err
	}

	return video, nil
}

func GetVideos() ([]models.Video, error) {

	var videos []models.Video

	db, err := getConn()

	if err != nil {
		return nil, err
	}

	q := `SELECT * FROM videos`

	rows, err := db.Query(q)

	if err != nil {
		return nil, err
	}

	for rows.Next() {

		var video models.Video

		if err := rows.Scan(&video.ID, &video.Title, &video.Description, &video.Views, &video.Likes); err != nil {
			return nil, err
		}

		videos = append(videos, video)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return videos, nil
}

func DeleteVideo(videoID int) error {
	db, err := getConn()

	if err != nil {
		return err
	}

	q := `DELETE FROM videos WHERE id = ?`

	res, err := db.Exec(q, videoID)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	q = `DELETE FROM channel_video WHERE video_id = ?`

	if _, err := db.Exec(q, videoID); err != nil {
		return err
	}

	return nil

}

func GetVideosChannel(channelID int) ([]models.Video, error) {

	var IDsVideo []int

	var videos []models.Video

	dbChannelVideo, err := getConnChannelVideo()

	if err != nil {
		return nil, err
	}

	db, err := getConn()

	if err != nil {
		return []models.Video{}, err
	}

	q := `SELECT video_id FROM channel_video WHERE channel_id = ?`

	rows, err := dbChannelVideo.Query(q, channelID)

	if err != nil {
		return []models.Video{}, err
	}

	for rows.Next() {

		var id int

		if err := rows.Scan(&id); err != nil {
			return []models.Video{}, err
		}

		IDsVideo = append(IDsVideo, id)
	}

	if rows.Err() != nil {
		return []models.Video{}, rows.Err()
	}

	q = `SELECT * FROM videos WHERE id = ?`

	for _, id := range IDsVideo {

		var video models.Video

		if err := db.QueryRow(q, id).Scan(&video.ID, &video.Title, &video.Description, &video.Views, &video.Likes); err != nil {
			return []models.Video{}, err
		}

		videos = append(videos, video)
	}

	return videos, nil
}
func getConn() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "services/studio/internal/video/data/videos.db")

	if err != nil {
		return nil, err
	}

	return db, err
}

func getConnChannelVideo() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "services/studio/internal/video/data/channel_videos.db")

	if err != nil {
		return nil, err
	}

	return db, nil
}
