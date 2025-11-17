package model

import "time"

type Education struct {
	ID          int        `json:"id"`
	JobSeekerID int        `json:"job_seeker_id"`
	SchoolName  string     `json:"school_name"`
	Major       string     `json:"major"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Description string     `json:"description"`
}
