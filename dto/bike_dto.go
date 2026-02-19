package dto

// --- Bike DTOs ---

type CreateBikeRequest struct {
	Brand     string  `json:"brand"`
	Model     string  `json:"model"`
	Year      int     `json:"year"`
	Nickname  string  `json:"nickname"`
	Weight    float64 `json:"weight"`
	IsPrimary bool    `json:"is_primary"`
}

type UpdateBikeRequest struct {
	Brand     string  `json:"brand"`
	Model     string  `json:"model"`
	Year      int     `json:"year"`
	Nickname  string  `json:"nickname"`
	Weight    float64 `json:"weight"`
	IsPrimary bool    `json:"is_primary"`
}
