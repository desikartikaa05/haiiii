package model

type Company struct {
	ID            int    `json:"id"`
	UserID        int    `json:"user_id"`
	CompanyName   string `json:"company_name"`
	Description   string `json:"description"`
	Website       string `json:"website"`
	City          string `json:"city"`
	Province      string `json:"province"`
	ProfileImgURL string `json:"profile_img_url"`
	CompanyFocus  string `json:"company_focus"`
}
