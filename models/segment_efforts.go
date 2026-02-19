package models

import (
	"database/sql"
	"time"
	"vastra/db"
)

type SegmentEffort struct {
	ID               int64      `json:"id"`
	SegmentID        int64      `json:"segment_id"`
	ActivityID       int64      `json:"activity_id"`
	UserID           int64      `json:"user_id"`
	ElapsedTime      int        `json:"elapsed_time"`
	MovingTime       int        `json:"moving_time"`
	StartDate        *time.Time `json:"start_date"`
	AverageHeartrate float64    `json:"average_heartrate"`
	MaxHeartrate     float64    `json:"max_heartrate"`
	AverageWatts     float64    `json:"average_watts"`
	IsKOM            bool       `json:"is_kom"`
}

func (se *SegmentEffort) Save() error {
	query := `INSERT INTO segment_efforts(segment_id, activity_id, user_id, elapsed_time, moving_time, start_date, average_heartrate, max_heartrate, average_watts, is_kom) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(se.SegmentID, se.ActivityID, se.UserID, se.ElapsedTime, se.MovingTime, se.StartDate, se.AverageHeartrate, se.MaxHeartrate, se.AverageWatts, se.IsKOM)
	if err != nil {
		return err
	}
	se.ID, err = result.LastInsertId()
	return err
}

// GetLeaderboard returns all efforts for a segment ordered by elapsed_time (ascending = fastest first)
func GetLeaderboard(segmentID int64) ([]SegmentEffort, error) {
	query := `SELECT id, segment_id, activity_id, user_id, elapsed_time, moving_time, start_date, average_heartrate, max_heartrate, average_watts, is_kom FROM segment_efforts WHERE segment_id = ? ORDER BY elapsed_time ASC`
	rows, err := db.DB.Query(query, segmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var efforts []SegmentEffort
	for rows.Next() {
		var se SegmentEffort
		var startDate sql.NullTime
		err := rows.Scan(&se.ID, &se.SegmentID, &se.ActivityID, &se.UserID, &se.ElapsedTime, &se.MovingTime, &startDate, &se.AverageHeartrate, &se.MaxHeartrate, &se.AverageWatts, &se.IsKOM)
		if err != nil {
			return nil, err
		}
		if startDate.Valid {
			se.StartDate = &startDate.Time
		}
		efforts = append(efforts, se)
	}
	return efforts, nil
}

func GetSegmentEffortsByUserID(userID int64) ([]SegmentEffort, error) {
	query := `SELECT id, segment_id, activity_id, user_id, elapsed_time, moving_time, start_date, average_heartrate, max_heartrate, average_watts, is_kom FROM segment_efforts WHERE user_id = ? ORDER BY elapsed_time ASC`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var efforts []SegmentEffort
	for rows.Next() {
		var se SegmentEffort
		var startDate sql.NullTime
		err := rows.Scan(&se.ID, &se.SegmentID, &se.ActivityID, &se.UserID, &se.ElapsedTime, &se.MovingTime, &startDate, &se.AverageHeartrate, &se.MaxHeartrate, &se.AverageWatts, &se.IsKOM)
		if err != nil {
			return nil, err
		}
		if startDate.Valid {
			se.StartDate = &startDate.Time
		}
		efforts = append(efforts, se)
	}
	return efforts, nil
}
