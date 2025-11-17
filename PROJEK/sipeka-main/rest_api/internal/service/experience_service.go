package service

import (
	"errors"

	"sipeka/internal/model"
	"sipeka/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetExperiences(db *pgxpool.Pool, userID int) ([]model.Experience, error) {
	jobSeeker, err := repository.GetJobSeekerByUserID(db, userID)
	if err != nil {
		return nil, errors.New("user is not a registered job seeker")
	}

	return repository.GetExperiencesByJobSeekerID(db, jobSeeker.ID)
}

func GetExperienceById(db *pgxpool.Pool, userID, experienceID int) (*model.Experience, error) {
	jobSeeker, err := repository.GetJobSeekerByUserID(db, userID)
	if err != nil {
		return nil, errors.New("user is not a registered job seeker")
	}

	experience, err := repository.GetExperienceByID(db, experienceID, jobSeeker.ID)
	if err != nil {
		return nil, errors.New("experience not found or unauthorized access")
	}

	return experience, nil
}

func CreateExperience(db *pgxpool.Pool, userID int, req *model.Experience) error {
	jobSeeker, err := repository.GetJobSeekerByUserID(db, userID)
	if err != nil {
		return errors.New("user is not a registered job seeker")
	}

	req.JobSeekerID = jobSeeker.ID
	return repository.CreateExperience(db, req)
}

func UpdateExperience(db *pgxpool.Pool, userID int, req *model.Experience) error {
	jobSeeker, err := repository.GetJobSeekerByUserID(db, userID)
	if err != nil {
		return errors.New("user is not a registered job seeker")
	}

	req.JobSeekerID = jobSeeker.ID
	return repository.UpdateExperience(db, req)
}

func DeleteExperience(db *pgxpool.Pool, id, jobSeekerID int) error {
	return repository.DeleteExperience(db, id, jobSeekerID)
}
