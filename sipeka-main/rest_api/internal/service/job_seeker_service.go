package service

import (
	"sipeka/internal/model"
	"sipeka/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetJobSeekerProfile(db *pgxpool.Pool, userID int) (*model.JobSeeker, error) {
	return repository.GetJobSeekerByUserID(db, userID)
}

func UpdateJobSeekerProfile(db *pgxpool.Pool, js model.JobSeeker) error {
	return repository.UpdateJobSeeker(db, js)
}
