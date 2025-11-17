package repository

import (
	"context"
	"sipeka/internal/model"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InsertSkill(db *pgxpool.Pool, s model.Skill) error {
	query := `
		INSERT INTO skills (user_id, name, level, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	now := time.Now().UTC().Format(time.RFC3339)
	row := db.QueryRow(context.Background(), query, s.UserID, s.Name, s.Level, now, now)
	var id int
	if err := row.Scan(&id); err != nil {
		return err
	}
	s.ID = id
	return nil
}

func GetSkillsByUserID(db *pgxpool.Pool, userID int) ([]model.Skill, error) {
	query := `SELECT id, user_id, name, level, COALESCE(created_at,''), COALESCE(updated_at,'') FROM skills WHERE user_id=$1`
	rows, err := db.Query(context.Background(), query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Skill
	for rows.Next() {
		var s model.Skill
		if err := rows.Scan(&s.ID, &s.UserID, &s.Name, &s.Level, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func UpdateSkill(db *pgxpool.Pool, s model.Skill) error {
	query := `UPDATE skills SET name=$1, level=$2, updated_at=$3 WHERE id=$4 AND user_id=$5`
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(context.Background(), query, s.Name, s.Level, now, s.ID, s.UserID)
	return err
}

func DeleteSkill(db *pgxpool.Pool, id, userID int) error {
	query := `DELETE FROM skills WHERE id=$1 AND user_id=$2`
	_, err := db.Exec(context.Background(), query, id, userID)
	return err
}
