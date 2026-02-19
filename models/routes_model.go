package models

import (
	"time"
	"vastra/db"
)

type Route struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Name          string    `json:"name" binding:"required"`
	Description   string    `json:"description"`
	Distance      float64   `json:"distance"`
	ElevationGain float64   `json:"elevation_gain"`
	MapPolyline   string    `json:"map_polyline"`
	IsPrivate     bool      `json:"is_private"`
	CreatedAt     time.Time `json:"created_at"`
}

func (r *Route) Save() error {
	query := `INSERT INTO routes(user_id, name, description, distance, elevation_gain, map_polyline, is_private) VALUES (?, ?, ?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(r.UserID, r.Name, r.Description, r.Distance, r.ElevationGain, r.MapPolyline, r.IsPrivate)
	if err != nil {
		return err
	}
	r.ID, err = result.LastInsertId()
	return err
}

func GetRoutesByUserID(userID int64) ([]Route, error) {
	query := `SELECT id, user_id, name, description, distance, elevation_gain, map_polyline, is_private, created_at FROM routes WHERE user_id = ?`
	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []Route
	for rows.Next() {
		var r Route
		err := rows.Scan(&r.ID, &r.UserID, &r.Name, &r.Description, &r.Distance, &r.ElevationGain, &r.MapPolyline, &r.IsPrivate, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		routes = append(routes, r)
	}
	return routes, nil
}

func GetRouteByID(id int64) (*Route, error) {
	query := `SELECT id, user_id, name, description, distance, elevation_gain, map_polyline, is_private, created_at FROM routes WHERE id = ?`
	row := db.DB.QueryRow(query, id)

	var r Route
	err := row.Scan(&r.ID, &r.UserID, &r.Name, &r.Description, &r.Distance, &r.ElevationGain, &r.MapPolyline, &r.IsPrivate, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (r *Route) Update() error {
	query := `UPDATE routes SET name = ?, description = ?, distance = ?, elevation_gain = ?, map_polyline = ?, is_private = ? WHERE id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(r.Name, r.Description, r.Distance, r.ElevationGain, r.MapPolyline, r.IsPrivate, r.ID)
	return err
}

func (r *Route) Delete() error {
	query := `DELETE FROM routes WHERE id = ?`
	_, err := db.DB.Exec(query, r.ID)
	return err
}
