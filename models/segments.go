package models

import (
	"time"
	"vastra/db"
)

type Segment struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name" binding:"required"`
	Distance      float64   `json:"distance"`
	AverageGrade  float64   `json:"average_grade"`
	MaximumGrade  float64   `json:"maximum_grade"`
	ElevationHigh float64   `json:"elevation_high"`
	ElevationLow  float64   `json:"elevation_low"`
	StartLatlng   string    `json:"start_latlng"`
	EndLatlng     string    `json:"end_latlng"`
	MapPolyline   string    `json:"map_polyline"`
	IsPrivate     bool      `json:"is_private"`
	CreatedAt     time.Time `json:"created_at"`
}

func (s *Segment) Save() error {
	query := `INSERT INTO segments(name, distance, average_grade, maximum_grade, elevation_high, elevation_low, start_latlng, end_latlng, map_polyline, is_private) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(s.Name, s.Distance, s.AverageGrade, s.MaximumGrade, s.ElevationHigh, s.ElevationLow, s.StartLatlng, s.EndLatlng, s.MapPolyline, s.IsPrivate)
	if err != nil {
		return err
	}
	s.ID, err = result.LastInsertId()
	return err
}

func GetAllSegments() ([]Segment, error) {
	query := `SELECT id, name, distance, average_grade, maximum_grade, elevation_high, elevation_low, start_latlng, end_latlng, map_polyline, is_private, created_at FROM segments WHERE is_private = 0`
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var segments []Segment
	for rows.Next() {
		var s Segment
		err := rows.Scan(&s.ID, &s.Name, &s.Distance, &s.AverageGrade, &s.MaximumGrade, &s.ElevationHigh, &s.ElevationLow, &s.StartLatlng, &s.EndLatlng, &s.MapPolyline, &s.IsPrivate, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		segments = append(segments, s)
	}
	return segments, nil
}

func GetSegmentByID(id int64) (*Segment, error) {
	query := `SELECT id, name, distance, average_grade, maximum_grade, elevation_high, elevation_low, start_latlng, end_latlng, map_polyline, is_private, created_at FROM segments WHERE id = ?`
	row := db.DB.QueryRow(query, id)

	var s Segment
	err := row.Scan(&s.ID, &s.Name, &s.Distance, &s.AverageGrade, &s.MaximumGrade, &s.ElevationHigh, &s.ElevationLow, &s.StartLatlng, &s.EndLatlng, &s.MapPolyline, &s.IsPrivate, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
