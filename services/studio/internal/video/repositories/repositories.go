package repositories

import (
	"database/sql"

	"github.com/st4pasha/YouTube-Clone/services/studio/internal/video/models"
)

func CreateVideo(title, description string) (models.Video, error) {

	var videoID int

	db, err := getConn()

	if err != nil {
		return models.Video{}, err
	}

	q := `INSERT INTO videos(title, description, views, likes) VALUES (?, ?, ?, ?) RETURNING id`

	err = db.QueryRow(q, title, description, 0, 0).Scan(&videoID)

	if err != nil {
		return models.Video{}, err
	}

	
	return models.Video{ID: videoID, Title: title, Description: description, Views: 0, Likes: 0}, nil
}

func getConn() (*sql.DB, error){
	db, err := sql.Open("sqlite3", "services/studio/internal/video/data/videos.db")

	if err != nil {
		return nil, err
	}
	
	return db, err
}