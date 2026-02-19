package models

import (
	"time"
	"vastra/db"
)

type Kudo struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	ActivityID int64     `json:"activity_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func GiveKudos(userID, activityID int64) error {
	query := `INSERT INTO kudos(user_id, activity_id) VALUES (?, ?)`
	_, err := db.DB.Exec(query, userID, activityID)
	return err
}

func RemoveKudos(userID, activityID int64) error {
	query := `DELETE FROM kudos WHERE user_id = ? AND activity_id = ?`
	_, err := db.DB.Exec(query, userID, activityID)
	return err
}

func GetKudosByActivityID(activityID int64) ([]Kudo, error) {
	query := `SELECT id, user_id, activity_id, created_at FROM kudos WHERE activity_id = ?`
	rows, err := db.DB.Query(query, activityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kudos []Kudo
	for rows.Next() {
		var k Kudo
		err := rows.Scan(&k.ID, &k.UserID, &k.ActivityID, &k.CreatedAt)
		if err != nil {
			return nil, err
		}
		kudos = append(kudos, k)
	}
	return kudos, nil
}

func GetKudosCount(activityID int64) (int, error) {
	query := `SELECT COUNT(*) FROM kudos WHERE activity_id = ?`
	var count int
	err := db.DB.QueryRow(query, activityID).Scan(&count)
	return count, err
}
