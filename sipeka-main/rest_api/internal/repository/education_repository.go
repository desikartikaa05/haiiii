package repository

import (
	"context"
	"sipeka/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetEducationsByJobSeekerID(db *pgxpool.Pool, jobSeekerID int) ([]model.Education, error) {
	query := `SELECT id, job_seeker_id, school_name, major, start_date, end_date, description FROM educations WHERE job_seeker_id = $1`
	rows, err := db.Query(context.Background(), query, jobSeekerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Education
	for rows.Next() {
		var e model.Education
		if err := rows.Scan(&e.ID, &e.JobSeekerID, &e.SchoolName, &e.Major, &e.StartDate, &e.EndDate, &e.Description); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}

func GetEducationByID(db *pgxpool.Pool, id, jobSeekerID int) (*model.Education, error) {
	query := `
		SELECT id, job_seeker_id, school_name, major, start_date, end_date, description
		FROM educations
		WHERE id = $1 AND job_seeker_id = $2
	`
	var e model.Education
	err := db.QueryRow(context.Background(), query, id, jobSeekerID).Scan(
		&e.ID, &e.JobSeekerID, &e.SchoolName, &e.Major, &e.StartDate, &e.EndDate, &e.Description,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func CreateEducation(db *pgxpool.Pool, e *model.Education) error {
	query := `INSERT INTO educations (job_seeker_id, school_name, major, start_date, end_date, description)
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := db.Exec(context.Background(), query, e.JobSeekerID, e.SchoolName, e.Major, e.StartDate, e.EndDate, e.Description)
	return err
}

func UpdateEducation(db *pgxpool.Pool, e *model.Education) error {
	query := `UPDATE educations SET school_name=$1, major=$2, start_date=$3, end_date=$4, description=$5 WHERE id=$6 AND job_seeker_id=$7`
	_, err := db.Exec(context.Background(), query, e.SchoolName, e.Major, e.StartDate, e.EndDate, e.Description, e.ID, e.JobSeekerID)
	return err
}

func DeleteEducation(db *pgxpool.Pool, id, jobSeekerID int) error {
	query := `DELETE FROM educations WHERE id=$1 AND job_seeker_id=$2`
	_, err := db.Exec(context.Background(), query, id, jobSeekerID)
	return err
}
