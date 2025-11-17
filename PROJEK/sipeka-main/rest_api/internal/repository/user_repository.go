package repository

import (
	"context"
	"sipeka/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetUserByUsername(db *pgxpool.Pool, username string) (*model.User, error) {
	query := `
		SELECT id, username, email, password, role, created_at, updated_at
		FROM users
		WHERE username = $1
	`
	row := db.QueryRow(context.Background(), query, username)

	var user model.User
	if err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.Role, &user.CreatedAt, &user.UpdatedAt); err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByID(db *pgxpool.Pool, userID int) (*model.User, error) {
	query := `
		SELECT id, username, email, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	row := db.QueryRow(context.Background(), query, userID)

	var user model.User
	if err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt); err != nil {
		return nil, err
	}
	return &user, nil
}

func InsertUser(db *pgxpool.Pool, username, email, hashedPassword, role string) (int, error) {
	query := `
		INSERT INTO users (username, email, password, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	var userID int
	err := db.QueryRow(context.Background(), query, username, email, hashedPassword, role).Scan(&userID)
	return userID, err
}
