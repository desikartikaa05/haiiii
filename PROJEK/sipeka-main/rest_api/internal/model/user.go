package model

import "time"

type User struct {
	ID        int
	Username  string
	Email     string
	Password  string
	Role      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

const (
	RoleJobSeeker = "job_seeker"
	RoleCompany   = "company"
)
