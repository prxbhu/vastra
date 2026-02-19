package dto

// --- Club DTOs ---

type CreateClubRequest struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	City          string `json:"city"`
	State         string `json:"state"`
	Country       string `json:"country"`
	IsPrivate     bool   `json:"is_private"`
	CoverPhotoURL string `json:"cover_photo_url"`
}

type UpdateClubRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	City          string `json:"city"`
	State         string `json:"state"`
	Country       string `json:"country"`
	IsPrivate     bool   `json:"is_private"`
	CoverPhotoURL string `json:"cover_photo_url"`
}
