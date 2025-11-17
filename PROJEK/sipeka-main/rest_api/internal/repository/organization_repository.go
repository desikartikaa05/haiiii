package repository

import (
	"context"
	"sipeka/internal/model"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InsertOrganization(db *pgxpool.Pool, o model.Organization) error {
	query := `
		INSERT INTO organizations (user_id, name, parent_id, role, start_year, end_year, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id
	`
	now := time.Now().UTC().Format(time.RFC3339)
	var id int
	parent := interface{}(nil)
	if o.ParentID != nil { parent = *o.ParentID }
	endYear := interface{}(nil)
	if o.EndYear != nil { endYear = *o.EndYear }

	row := db.QueryRow(context.Background(), query, o.UserID, o.Name, parent, o.Role, o.StartYear, endYear, now, now)
	if err := row.Scan(&id); err != nil {
		return err
	}
	o.ID = id
	return nil
}

func GetOrgsByUser(db *pgxpool.Pool, userID int) ([]model.Organization, error) {
	query := `SELECT id, user_id, name, parent_id, role, start_year, end_year, COALESCE(created_at,''), COALESCE(updated_at,'') FROM organizations WHERE user_id=$1`
	rows, err := db.Query(context.Background(), query, userID)
	if err != nil { return nil, err }
	defer rows.Close()

	var out []model.Organization
	for rows.Next() {
		var o model.Organization
		var parentNull *int
		var endYearNull *int
		if err := rows.Scan(&o.ID, &o.UserID, &o.Name, &parentNull, &o.Role, &o.StartYear, &endYearNull, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		o.ParentID = parentNull
		o.EndYear = endYearNull
		out = append(out, o)
	}
	return out, nil
}

func UpdateOrganization(db *pgxpool.Pool, o model.Organization) error {
	query := `UPDATE organizations SET name=$1, parent_id=$2, role=$3, start_year=$4, end_year=$5, updated_at=$6 WHERE id=$7 AND user_id=$8`
	parent := interface{}(nil)
	if o.ParentID != nil { parent = *o.ParentID }
	endYear := interface{}(nil)
	if o.EndYear != nil { endYear = *o.EndYear }
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(context.Background(), query, o.Name, parent, o.Role, o.StartYear, endYear, now, o.ID, o.UserID)
	return err
}

func DeleteOrganization(db *pgxpool.Pool, id, userID int) error {
	query := `DELETE FROM organizations WHERE id=$1 AND user_id=$2`
	_, err := db.Exec(context.Background(), query, id, userID)
	return err
}
