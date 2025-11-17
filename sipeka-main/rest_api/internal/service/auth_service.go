package service

import (
	"errors"

	"sipeka/internal/model"
	"sipeka/internal/repository"
	"sipeka/pkg/auth"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func SignIn(db *pgxpool.Pool, username, password string) (string, error) {
	user, err := repository.GetUserByUsername(db, username)
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid username or password")
	}

	token, err := auth.GenerateJWT(user.ID, user.Username, user.Role)
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	return token, nil
}

func SignUpJobSeeker(db *pgxpool.Pool, username, email, password, fullName, city, province string) error {
	if username == "" || email == "" || password == "" {
		return errors.New("username, email, and password are required")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userID, err := repository.InsertUser(db, username, email, string(hashed), model.RoleJobSeeker)
	if err != nil {
		return err
	}

	return repository.InsertJobSeeker(db, userID, fullName, city, province)
}

func SignUpCompany(db *pgxpool.Pool, username, email, password, companyName, website, city, province string) error {
	if username == "" || email == "" || password == "" {
		return errors.New("username, email, and password are required")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userID, err := repository.InsertUser(db, username, email, string(hashed), model.RoleCompany)
	if err != nil {
		return err
	}

	return repository.InsertCompany(db, userID, companyName, website, city, province)
}

func GetUserByToken(db *pgxpool.Pool, tokenString string) (*model.User, error) {
	if tokenString == "" {
		return nil, errors.New("missing token")
	}

	claims, err := auth.ParseJWT(tokenString)
	if err != nil {
		return nil, errors.New("invalid token")
	}

	user, err := repository.GetUserByID(db, claims.UserID)
	if err != nil {
		return nil, err
	}

	return user, nil
}
