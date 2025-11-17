package repository

import (
	"context"
	"sipeka/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateJobByCompany(db *pgxpool.Pool, e *model.Job) error {
	query := `INSERT INTO jobs (company_id, title, description, requirements, salary_range, is_publish)
	          VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := db.Exec(context.Background(), query, e.CompanyId, e.Title, e.Description, e.Requirements, e.SalaryRange, e.IsPublish)
	return err
}

func GetJobsByCompany(db *pgxpool.Pool, companyID int) ([]model.Job, error) {
	query := `SELECT * FROM jobs WHERE company_id = $1`
	rows, err := db.Query(context.Background(), query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Job
	for rows.Next() {
		var e model.Job
		if err := rows.Scan(&e.ID, &e.CompanyId, &e.Title, &e.Description, &e.Requirements, &e.SalaryRange, &e.IsPublish); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}

func GetJobByID(db *pgxpool.Pool, id int) (*model.Job, error) {
	query := `
		SELECT *
		FROM jobs
		WHERE id = $1
	`
	var e model.Job
	err := db.QueryRow(context.Background(), query, id).Scan(
		&e.ID, &e.CompanyId, &e.Title, &e.Description, &e.Requirements, &e.SalaryRange, &e.IsPublish, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func UpdateJob(db *pgxpool.Pool, e *model.Job) error {
	query := `UPDATE jobs SET title=$1, description=$2, requirements=$3, salary_range=$4, is_publish=$5 WHERE id=$6 AND company_id=$7`
	_, err := db.Exec(context.Background(), query, e.Title, e.Description, e.Requirements, e.SalaryRange, e.IsPublish, e.ID, e.CompanyId)
	return err
}

func DeleteJob(db *pgxpool.Pool, id, companyId int) error {
	query := `DELETE FROM jobs WHERE id=$1 AND company_id=$2`
	_, err := db.Exec(context.Background(), query, id, companyId)
	return err
}

func GetAllJobsPublished(db *pgxpool.Pool) ([]model.Job, error) {
	query := `
		SELECT 
			j.id, 
			j.company_id, 
			j.title, 
			j.description, 
			j.requirements, 
			j.salary_range, 
			j.is_publish,
			c.id, 
			c.company_name, 
			c.description, 
			c.website, 
			c.city, 
			c.province, 
			c.profile_img_url, 
			c.company_focus
		FROM jobs j
		JOIN companies c ON j.company_id = c.id
		WHERE j.is_publish = TRUE
		ORDER BY j.created_at DESC;
	`

	rows, err := db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Job
	for rows.Next() {
		var job model.Job
		var company model.Company

		err := rows.Scan(
			&job.ID,
			&job.CompanyId,
			&job.Title,
			&job.Description,
			&job.Requirements,
			&job.SalaryRange,
			&job.IsPublish,
			&company.ID,
			&company.CompanyName,
			&company.Description,
			&company.Website,
			&company.City,
			&company.Province,
			&company.ProfileImgURL,
			&company.CompanyFocus,
		)
		if err != nil {
			return nil, err
		}

		job.Company = company
		list = append(list, job)
	}

	return list, nil
}

func GetJobPublishedByID(db *pgxpool.Pool, id int) (*model.Job, error) {
	query := `
		SELECT 
			j.id,
			j.company_id,
			j.title,
			j.description,
			j.requirements,
			j.salary_range,
			j.is_publish,
			j.created_at,
			j.updated_at,
			c.id,
			c.company_name,
			c.description,
			c.website,
			c.city,
			c.province,
			c.profile_img_url,
			c.company_focus
		FROM jobs j
		JOIN companies c ON j.company_id = c.id
		WHERE j.id = $1 AND j.is_publish = TRUE
	`

	var job model.Job
	var company model.Company

	err := db.QueryRow(context.Background(), query, id).Scan(
		&job.ID,
		&job.CompanyId,
		&job.Title,
		&job.Description,
		&job.Requirements,
		&job.SalaryRange,
		&job.IsPublish,
		&job.CreatedAt,
		&job.UpdatedAt,
		&company.ID,
		&company.CompanyName,
		&company.Description,
		&company.Website,
		&company.City,
		&company.Province,
		&company.ProfileImgURL,
		&company.CompanyFocus,
	)
	if err != nil {
		return nil, err
	}

	job.Company = company
	return &job, nil
}
