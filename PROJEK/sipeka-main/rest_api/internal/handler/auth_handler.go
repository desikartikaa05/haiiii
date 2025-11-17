package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"sipeka/internal/service"
	"sipeka/pkg/response"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SignIn(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type loginRequest struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		token, err := service.SignIn(db, req.Username, req.Password)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, err.Error())
			return
		}

		response.JSON(w, http.StatusOK, map[string]any{
			"message": "login success",
			"token":   token,
		})
	}
}

func SignUpJobSeeker(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type request struct {
			Username string `json:"username"`
			Email    string `json:"email"`
			Password string `json:"password"`
			FullName string `json:"full_name"`
			City     string `json:"city"`
			Province string `json:"province"`
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		err := service.SignUpJobSeeker(db, req.Username, req.Email, req.Password, req.FullName, req.City, req.Province)
		if err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		response.JSON(w, http.StatusCreated, map[string]any{
			"message": "job seeker signup successfully",
		})
	}
}

func SignUpCompany(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type request struct {
			Username    string `json:"username"`
			Email       string `json:"email"`
			Password    string `json:"password"`
			CompanyName string `json:"company_name"`
			Website     string `json:"website"`
			City        string `json:"city"`
			Province    string `json:"province"`
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		err := service.SignUpCompany(db, req.Username, req.Email, req.Password, req.CompanyName, req.Website, req.City, req.Province)
		if err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		response.JSON(w, http.StatusCreated, map[string]any{
			"message": "company registered successfully",
		})
	}
}

func GetMe(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			response.Error(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		user, err := service.GetUserByToken(db, token)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, err.Error())
			return
		}

		response.JSON(w, http.StatusOK, map[string]any{
			"id":        user.ID,
			"username":  user.Username,
			"email":     user.Email,
			"role":      user.Role,
			"createdAt": user.CreatedAt,
		})
	}
}
