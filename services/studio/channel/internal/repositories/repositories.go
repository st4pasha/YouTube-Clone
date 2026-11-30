package repositories

import (
	"database/sql"

	"github.com/st4pasha/YouTube-Clone/services/studio/channel/internal/models"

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
func getConn() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "services/studio/channel/internal/data/channel.db")
	if err != nil {
		return nil, err
	}

	return db, nil
}