package model

import "time"

type Experience struct {
	ID          int        `json:"id"`
	JobSeekerID int        `json:"job_seeker_id"`
	Title       string     `json:"title"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Description string     `json:"description"`
}
