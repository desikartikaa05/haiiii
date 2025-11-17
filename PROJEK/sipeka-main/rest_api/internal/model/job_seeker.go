package model

type JobSeeker struct {
	ID            int    `json:"id"`
	UserID        int    `json:"user_id"`
	FullName      string `json:"full_name"`
	ProfileImgURL string `json:"profile_img_url"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	City          string `json:"city"`
	Province      string `json:"province"`
	Summary       string `json:"summary"`
}
