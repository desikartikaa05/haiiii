package model

import "time"

type Job struct {
	ID           int    `json:"id"`
	CompanyId    int    `json:"company_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	SalaryRange  string `json:"salary_range"`
	IsPublish    bool   `json:"is_publish"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Company      Company `json:"company"`
}
