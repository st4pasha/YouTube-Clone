package repositories

import (
	"database/sql"
	"errors"

	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/models"
	videoModels "github.com/st4pasha/YouTube-Clone/services/studio/internal/video/models"

	_ "github.com/mattn/go-sqlite3"
)

func CreateChannel(channelName string) (models.Channel, error) {

	var id int

	db, err := getConn()

	if err != nil {
		return models.Channel{}, err
	}

	q := `INSERT INTO channels(channel_name, followers) VALUES(?, ?) RETURNING id`

	if err := db.QueryRow(q, channelName, 0).Scan(&id); err != nil {
		return models.Channel{}, err
	}

	return models.Channel{Id: id, ChannelName: channelName, Followers: 0}, nil
}

func SubscribeOnChannel(channelID int) error {
	db, err := getConn()

	if err != nil {
		return err
	}

	q := `UPDATE channels SET followers = followers + 1 WHERE id = ?`

	result, err := db.Exec(q, channelID)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func DeleteChannel(channelID int) error {
	db, err := getConn()
	if err != nil {
		return err
	}

	q := `DELETE FROM channels WHERE id = ?`

	result, err := db.Exec(q, channelID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func ExistsChannel(channelID int) (bool, error) {

	var titleChannel string

	db, err := getConn()

	if err != nil {
		return false, err
	}

	q := "SELECT id FROM channels WHERE id = ?"
	if err := db.QueryRow(q, channelID).Scan(&titleChannel); err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}

		return false, err
	}

	return true, nil

}

func GetVideosChannel(channelID int) ([]videoModels.Video, error) {

	var IDsVideo []int

	var videos []videoModels.Video
	db, err := getConn()

	if err != nil {
		return []videoModels.Video{}, err
	}

	q := `SELECT video_id FROM channel_video WHERE channel_id = ?`

	rows, err := db.Query(q, channelID)

	if err != nil {
		return []videoModels.Video{}, err
	}

	for rows.Next() {

		var id int

		if err := rows.Scan(&id); err != nil {
			return []videoModels.Video{}, err
		}

		IDsVideo = append(IDsVideo, id)
	}

	if rows.Err() != nil {
		return []videoModels.Video{}, rows.Err()
	}

	q = `SELECT * FROM videos WHERE id = ?`

	for _, id := range IDsVideo {

		var video videoModels.Video

		if err := db.QueryRow(q, id).Scan(&video.ID, &video.Title, &video.Description, &video.Views, &video.Likes); err != nil {
			return []videoModels.Video{}, err
		}

		videos = append(videos, video)
	}

	return videos, nil
}

func getConn() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "services/studio/internal/channel/data/channel.db")

	if err != nil {
		return nil, err
	}

	return db, nil
}
