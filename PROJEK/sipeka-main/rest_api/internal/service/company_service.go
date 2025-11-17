package service

import (
	"sipeka/internal/model"
	"sipeka/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetCompanyProfile(db *pgxpool.Pool, userID int) (*model.Company, error) {
	return repository.GetCompanyByUserID(db, userID)
}

func UpdateCompanyProfile(db *pgxpool.Pool, c model.Company) error {
	return repository.UpdateCompany(db, c)
}
