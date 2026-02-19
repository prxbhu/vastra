package models

import (
	"database/sql"
	"time"
	"vastra/db"
)

type Activity struct {
	ID                 int64      `json:"id"`
	UserID             int64      `json:"user_id"`
	BikeID             *int64     `json:"bike_id"`
	Name               string     `json:"name" binding:"required"`
	Description        string     `json:"description"`
	Type               string     `json:"type" binding:"required"`
	Distance           float64    `json:"distance"`
	MovingTime         int        `json:"moving_time"`
	ElapsedTime        int        `json:"elapsed_time"`
	TotalElevationGain float64    `json:"total_elevation_gain"`
	AverageSpeed       float64    `json:"average_speed"`
	MaxSpeed           float64    `json:"max_speed"`
	StartDate          *time.Time `json:"start_date"`
	StartLatlng        string     `json:"start_latlng"`
	EndLatlng          string     `json:"end_latlng"`
	MapPolyline        string     `json:"map_polyline"`
	IsPrivate          bool       `json:"is_private"`
	CreatedAt          time.Time  `json:"created_at"`
}

func (a *Activity) Save() error {
	query := `
	INSERT INTO activities(user_id, bike_id, name, description, type, distance, moving_time, elapsed_time, total_elevation_gain, average_speed, max_speed, start_date, start_latlng, end_latlng, map_polyline, is_private)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(a.UserID, a.BikeID, a.Name, a.Description, a.Type, a.Distance, a.MovingTime, a.ElapsedTime, a.TotalElevationGain, a.AverageSpeed, a.MaxSpeed, a.StartDate, a.StartLatlng, a.EndLatlng, a.MapPolyline, a.IsPrivate)
	if err != nil {
		return err
	}
	a.ID, err = result.LastInsertId()
	return err
}

func GetActivitiesByUserID(userID int64) ([]Activity, error) {
	query := `SELECT id, user_id, bike_id, name, description, type, distance, moving_time, elapsed_time, total_elevation_gain, average_speed, max_speed, start_date, start_latlng, end_latlng, map_polyline, is_private, created_at FROM activities WHERE user_id = ?`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []Activity
	for rows.Next() {
		var a Activity
		var bikeID sql.NullInt64
		var startDate sql.NullTime
		err := rows.Scan(&a.ID, &a.UserID, &bikeID, &a.Name, &a.Description, &a.Type, &a.Distance, &a.MovingTime, &a.ElapsedTime, &a.TotalElevationGain, &a.AverageSpeed, &a.MaxSpeed, &startDate, &a.StartLatlng, &a.EndLatlng, &a.MapPolyline, &a.IsPrivate, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		if bikeID.Valid {
			a.BikeID = &bikeID.Int64
		}
		if startDate.Valid {
			a.StartDate = &startDate.Time
		}
		activities = append(activities, a)
	}
	return activities, nil
}

func GetActivityByID(id int64) (*Activity, error) {
	query := `SELECT id, user_id, bike_id, name, description, type, distance, moving_time, elapsed_time, total_elevation_gain, average_speed, max_speed, start_date, start_latlng, end_latlng, map_polyline, is_private, created_at FROM activities WHERE id = ?`
	row := db.DB.QueryRow(query, id)

	var a Activity
	var bikeID sql.NullInt64
	var startDate sql.NullTime
	err := row.Scan(&a.ID, &a.UserID, &bikeID, &a.Name, &a.Description, &a.Type, &a.Distance, &a.MovingTime, &a.ElapsedTime, &a.TotalElevationGain, &a.AverageSpeed, &a.MaxSpeed, &startDate, &a.StartLatlng, &a.EndLatlng, &a.MapPolyline, &a.IsPrivate, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	if bikeID.Valid {
		a.BikeID = &bikeID.Int64
	}
	if startDate.Valid {
		a.StartDate = &startDate.Time
	}
	return &a, nil
}

func (a *Activity) Update() error {
	query := `
	UPDATE activities SET bike_id = ?, name = ?, description = ?, type = ?, distance = ?, moving_time = ?, elapsed_time = ?, total_elevation_gain = ?, average_speed = ?, max_speed = ?, start_date = ?, start_latlng = ?, end_latlng = ?, map_polyline = ?, is_private = ?
	WHERE id = ?
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(a.BikeID, a.Name, a.Description, a.Type, a.Distance, a.MovingTime, a.ElapsedTime, a.TotalElevationGain, a.AverageSpeed, a.MaxSpeed, a.StartDate, a.StartLatlng, a.EndLatlng, a.MapPolyline, a.IsPrivate, a.ID)
	return err
}

func (a *Activity) Delete() error {
	query := `DELETE FROM activities WHERE id = ?`
	_, err := db.DB.Exec(query, a.ID)
	return err
}

func GetFeedActivities(userID int64) ([]Activity, error) {
	query := `
	SELECT a.id, a.user_id, a.bike_id, a.name, a.description, a.type, a.distance, a.moving_time, a.elapsed_time, a.total_elevation_gain, a.average_speed, a.max_speed, a.start_date, a.start_latlng, a.end_latlng, a.map_polyline, a.is_private, a.created_at
	FROM activities a
	INNER JOIN followers f ON f.following_id = a.user_id
	WHERE f.follower_id = ? AND a.is_private = 0
	ORDER BY a.created_at DESC
	`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []Activity
	for rows.Next() {
		var a Activity
		var bikeID sql.NullInt64
		var startDate sql.NullTime
		err := rows.Scan(&a.ID, &a.UserID, &bikeID, &a.Name, &a.Description, &a.Type, &a.Distance, &a.MovingTime, &a.ElapsedTime, &a.TotalElevationGain, &a.AverageSpeed, &a.MaxSpeed, &startDate, &a.StartLatlng, &a.EndLatlng, &a.MapPolyline, &a.IsPrivate, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		if bikeID.Valid {
			a.BikeID = &bikeID.Int64
		}
		if startDate.Valid {
			a.StartDate = &startDate.Time
		}
		activities = append(activities, a)
	}
	return activities, nil
}
