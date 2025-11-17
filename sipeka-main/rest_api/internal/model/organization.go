package model

type Organization struct {
	ID        int     `json:"id"`
	UserID    int     `json:"user_id"`
	Name      string  `json:"name"`
	ParentID  *int    `json:"parent_id,omitempty"` // untuk struktur hirarki
	Role      string  `json:"role"`
	StartYear int     `json:"start_year"`
	EndYear   *int    `json:"end_year,omitempty"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}
