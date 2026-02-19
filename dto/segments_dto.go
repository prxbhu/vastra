package dto

// --- Segment DTOs ---

type CreateSegmentRequest struct {
	Name          string  `json:"name" binding:"required"`
	Distance      float64 `json:"distance"`
	AverageGrade  float64 `json:"average_grade"`
	MaximumGrade  float64 `json:"maximum_grade"`
	ElevationHigh float64 `json:"elevation_high"`
	ElevationLow  float64 `json:"elevation_low"`
	StartLatlng   string  `json:"start_latlng"`
	EndLatlng     string  `json:"end_latlng"`
	MapPolyline   string  `json:"map_polyline"`
	IsPrivate     bool    `json:"is_private"`
}

type CreateSegmentEffortRequest struct {
	SegmentID        int64   `json:"segment_id" binding:"required"`
	ActivityID       int64   `json:"activity_id" binding:"required"`
	ElapsedTime      int     `json:"elapsed_time"`
	MovingTime       int     `json:"moving_time"`
	StartDate        string  `json:"start_date"`
	AverageHeartrate float64 `json:"average_heartrate"`
	MaxHeartrate     float64 `json:"max_heartrate"`
	AverageWatts     float64 `json:"average_watts"`
	IsKOM            bool    `json:"is_kom"`
}

type LeaderboardEntry struct {
	Rank        int     `json:"rank"`
	UserID      int64   `json:"user_id"`
	Username    string  `json:"username"`
	ElapsedTime int     `json:"elapsed_time"`
	IsKOM       bool    `json:"is_kom"`
	AverageWatts float64 `json:"average_watts"`
}
