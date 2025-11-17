package repository

import (
	"context"
	"sipeka/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetExperiencesByJobSeekerID(db *pgxpool.Pool, jobSeekerID int) ([]model.Experience, error) {
	query := `SELECT id, job_seeker_id, title, start_date, end_date, description FROM experiences WHERE job_seeker_id = $1`
	rows, err := db.Query(context.Background(), query, jobSeekerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Experience
	for rows.Next() {
		var e model.Experience
		if err := rows.Scan(&e.ID, &e.JobSeekerID, &e.Title, &e.StartDate, &e.EndDate, &e.Description); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}

func GetExperienceByID(db *pgxpool.Pool, id, jobSeekerID int) (*model.Experience, error) {
	query := `
		SELECT id, job_seeker_id, title, start_date, end_date, description
		FROM experiences
		WHERE id = $1 AND job_seeker_id = $2
	`
	var e model.Experience
	err := db.QueryRow(context.Background(), query, id, jobSeekerID).Scan(
		&e.ID, &e.JobSeekerID, &e.Title, &e.StartDate, &e.EndDate, &e.Description,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func CreateExperience(db *pgxpool.Pool, e *model.Experience) error {
	query := `INSERT INTO experiences (job_seeker_id, title, start_date, end_date, description)
	          VALUES ($1, $2, $3, $4, $5)`
	_, err := db.Exec(context.Background(), query, e.JobSeekerID, e.Title, e.StartDate, e.EndDate, e.Description)
	return err
}

func UpdateExperience(db *pgxpool.Pool, e *model.Experience) error {
	query := `UPDATE experiences SET title=$1, start_date=$2, end_date=$3, description=$4 WHERE id=$5 AND job_seeker_id=$6`
	_, err := db.Exec(context.Background(), query, e.Title, e.StartDate, e.EndDate, e.Description, e.ID, e.JobSeekerID)
	return err
}

func DeleteExperience(db *pgxpool.Pool, id, jobSeekerID int) error {
	query := `DELETE FROM experiences WHERE id=$1 AND job_seeker_id=$2`
	_, err := db.Exec(context.Background(), query, id, jobSeekerID)
	return err
}
