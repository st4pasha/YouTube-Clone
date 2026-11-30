package repositories

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
	"github.com/st4pasha/YouTube-Clone/services/watch/internal/models"
)
func GetVideos() ([]models.Video, error) {
	var videos []models.Video = []models.Video{}

	db, err := getConn()
	if err != nil {
		return []models.Video{}, err
	}

	q := `SELECT id, title, description, views, likes FROM videos`

	rows, err := db.Query(q)

	if err != nil {
		return []models.Video{}, err
	}

	defer rows.Close()

	for rows.Next() {
		var (
			id          int
			title       string
			description string
			views       int
			likes       int
		)

		if err := rows.Scan(&id, &title, &description, &views, &likes); err != nil {
			return []models.Video{}, err
		}

		video := models.Video{Id: id, Title: title, Description: description, Views: views, Likes: likes}

		videos = append(videos, video)
	}

	if err := rows.Err(); err != nil {
		return []models.Video{}, err
	}

	return videos, nil
}
func getConn() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "services/watch/internal/data/videos.db")
	if err != nil {
		return nil, err
	}

	return db, nil
}
