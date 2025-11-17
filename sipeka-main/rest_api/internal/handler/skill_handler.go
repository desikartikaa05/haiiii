package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sipeka/internal/model"
	"sipeka/internal/service"
	"sipeka/pkg/middleware"
	"sipeka/pkg/response"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateSkill(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		var req model.Skill
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.UserID = claims.UserID

		if err := service.CreateSkill(db, req); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to create skill")
			return
		}
		response.JSON(w, http.StatusCreated, map[string]string{"message": "skill created"})
	}
}

func GetSkills(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		res := service.GetUserSkills(db, claims.UserID)
		if res.Err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to fetch skills")
			return
		}
		response.JSON(w, http.StatusOK, res.Value)
	}
}

func UpdateSkill(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		var req model.Skill
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.UserID = claims.UserID

		if err := service.UpdateSkill(db, req); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to update skill")
			return
		}
		response.JSON(w, http.StatusOK, map[string]string{"message": "skill updated"})
	}
}

func DeleteSkill(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if err := service.DeleteSkill(db, id, claims.UserID); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to delete skill")
			return
		}
		response.JSON(w, http.StatusOK, map[string]string{"message": "skill deleted"})
	}
}

func BatchNormalizeSkills(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		res := service.BatchNormalizeSkillNames(db, claims.UserID)
		if res.Err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to normalize")
			return
		}
		response.JSON(w, http.StatusOK, res.Value)
	}
}
