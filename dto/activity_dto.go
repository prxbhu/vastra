package dto

import "time"

// --- Activity DTOs ---

type CreateActivityRequest struct {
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
}

type UpdateActivityRequest struct {
	BikeID             *int64     `json:"bike_id"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	Type               string     `json:"type"`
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
}
