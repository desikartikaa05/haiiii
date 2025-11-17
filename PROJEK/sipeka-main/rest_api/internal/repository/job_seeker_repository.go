package repository

import (
	"context"
	"sipeka/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InsertJobSeeker(db *pgxpool.Pool, userID int, fullName, city, province string) error {
	query := `
		INSERT INTO job_seekers (user_id, full_name, city, province)
		VALUES ($1, $2, $3, $4)
	`
	_, err := db.Exec(context.Background(), query, userID, fullName, city, province)
	return err
}

func GetJobSeekerByUserID(db *pgxpool.Pool, userID int) (*model.JobSeeker, error) {
	query := `
		SELECT 
			id, 
			user_id, 
			full_name, 
			COALESCE(profile_img_url, '') AS profile_img_url,
			COALESCE(phone, '') AS phone,
			COALESCE(email, '') AS email,
			COALESCE(city, '') AS city,
			COALESCE(province, '') AS province,
			COALESCE(summary, '') AS summary
		FROM job_seekers
		WHERE user_id = $1
	`
	row := db.QueryRow(context.Background(), query, userID)

	var js model.JobSeeker
	err := row.Scan(&js.ID, &js.UserID, &js.FullName, &js.ProfileImgURL, &js.Phone, &js.Email, &js.City, &js.Province, &js.Summary)
	if err != nil {
		return nil, err
	}
	return &js, nil
}

func UpdateJobSeeker(db *pgxpool.Pool, js model.JobSeeker) error {
	query := `
		UPDATE job_seekers 
		SET full_name=$1, profile_img_url=$2, phone=$3, email=$4, city=$5, province=$6, summary=$7
		WHERE user_id=$8
	`
	_, err := db.Exec(context.Background(), query,
		js.FullName, js.ProfileImgURL, js.Phone, js.Email, js.City, js.Province, js.Summary, js.UserID)
	return err
}
