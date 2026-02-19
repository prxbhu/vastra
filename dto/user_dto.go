package dto

// --- User DTOs ---

type SignupRequest struct {
	Username  string  `json:"username" binding:"required"`
	Email     string  `json:"email" binding:"required"`
	Password  string  `json:"password" binding:"required"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	Country   string  `json:"country"`
	Weight    float64 `json:"weight"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	Bio           string  `json:"bio"`
	ProfilePicURL string  `json:"profile_pic_url"`
	City          string  `json:"city"`
	State         string  `json:"state"`
	Country       string  `json:"country"`
	Weight        float64 `json:"weight"`
}

type UserProfileResponse struct {
	ID            int64   `json:"id"`
	Username      string  `json:"username"`
	Email         string  `json:"email"`
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	Bio           string  `json:"bio"`
	ProfilePicURL string  `json:"profile_pic_url"`
	City          string  `json:"city"`
	State         string  `json:"state"`
	Country       string  `json:"country"`
	Weight        float64 `json:"weight"`
}
