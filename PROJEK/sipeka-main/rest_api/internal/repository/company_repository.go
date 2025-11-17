package repository

import (
	"context"
	"sipeka/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InsertCompany(db *pgxpool.Pool, userID int, companyName, website, city, province string) error {
	query := `
		INSERT INTO companies (user_id, company_name, website, city, province)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := db.Exec(context.Background(), query, userID, companyName, website, city, province)
	return err
}

func GetCompanyByUserID(db *pgxpool.Pool, userID int) (*model.Company, error) {
	query := `
		SELECT 
			id, 
			user_id, 
			company_name, 
			COALESCE(description, '') AS description,
			website,
			city,
			province,
			COALESCE(profile_img_url, '') AS profile_img_url,
			COALESCE(company_focus, '') AS company_focus
		FROM companies
		WHERE user_id = $1
	`
	row := db.QueryRow(context.Background(), query, userID)

	var c model.Company
	err := row.Scan(&c.ID, &c.UserID, &c.CompanyName, &c.Description, &c.Website, &c.City, &c.Province, &c.ProfileImgURL, &c.CompanyFocus)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateCompany(db *pgxpool.Pool, c model.Company) error {
	query := `
		UPDATE companies
		SET company_name=$1, description=$2, website=$3, city=$4, province=$5, profile_img_url=$6, company_focus=$7
		WHERE user_id=$8
	`
	_, err := db.Exec(context.Background(), query,
		c.CompanyName, c.Description, c.Website, c.City, c.Province, c.ProfileImgURL, c.CompanyFocus, c.UserID)
	return err
}
