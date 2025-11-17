package service

import (
	"errors"

	"sipeka/internal/model"
	"sipeka/internal/repository"
	"sipeka/pkg/tools"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetEducations(db *pgxpool.Pool, userID int) ([]model.Education, error) {
	return tools.ThenMap(
		tools.Try(func() (*model.JobSeeker, error) {
			return repository.GetJobSeekerByUserID(db, userID)
		}).MapErr(func(err error) error {
			return errors.New("user is not a registered job seeker")
		}),
		func(js *model.JobSeeker) ([]model.Education, error) {
			return repository.GetEducationsByJobSeekerID(db, js.ID)
		},
	).Unwrap()
}

func GetEducationById(db *pgxpool.Pool, userID, educationID int) (*model.Education, error) {
	return tools.ThenMap(
		tools.Try(func() (*model.JobSeeker, error) {
			return repository.GetJobSeekerByUserID(db, userID)
		}).MapErr(func(err error) error {
			return errors.New("user is not a registered job seeker")
		}),
		func(js *model.JobSeeker) (*model.Education, error) {
			edu, err := repository.GetEducationByID(db, educationID, js.ID)
			if err != nil {
				return nil, errors.New("education not found or unauthorized access")
			}
			return edu, nil
		},
	).Unwrap()
}

func CreateEducation(db *pgxpool.Pool, userID int, req *model.Education) error {
	_, err := tools.ThenMap(
		tools.Try(func() (*model.JobSeeker, error) {
			return repository.GetJobSeekerByUserID(db, userID)
		}).MapErr(func(err error) error {
			return errors.New("user is not a registered job seeker")
		}),
		func(js *model.JobSeeker) (struct{}, error) {
			req.JobSeekerID = js.ID
			return struct{}{}, repository.CreateEducation(db, req)
		},
	).Unwrap()
	return err
}

func UpdateEducation(db *pgxpool.Pool, userID int, req *model.Education) error {
	_, err := tools.ThenMap(
		tools.Try(func() (*model.JobSeeker, error) {
			return repository.GetJobSeekerByUserID(db, userID)
		}).MapErr(func(err error) error {
			return errors.New("user is not a registered job seeker")
		}),
		func(js *model.JobSeeker) (struct{}, error) {
			req.JobSeekerID = js.ID
			return struct{}{}, repository.UpdateEducation(db, req)
		},
	).Unwrap()
	return err
}

func DeleteEducation(db *pgxpool.Pool, id, jobSeekerID int) error {
	_, err := tools.Try(func() (struct{}, error) {
		return struct{}{}, repository.DeleteEducation(db, id, jobSeekerID)
	}).Unwrap()
	return err
}
