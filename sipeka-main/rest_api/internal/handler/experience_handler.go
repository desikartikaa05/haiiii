package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"sipeka/internal/model"
	"sipeka/internal/service"
	"sipeka/pkg/middleware"
	"sipeka/pkg/response"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetExperiences(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		data, err := service.GetExperiences(db, claims.UserID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to fetch experience")
			return
		}
		response.JSON(w, http.StatusOK, data)
	}
}

func CreateExperience(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		var req model.Experience
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if err := service.CreateExperience(db, claims.UserID, &req); err != nil {
			log.Printf("%v", err)
			response.Error(w, http.StatusInternalServerError, "failed to create experience")
			return
		}
		response.JSON(w, http.StatusCreated, map[string]string{"message": "experience created"})
	}
}

func UpdateExperience(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		path := strings.TrimPrefix(r.URL.Path, "/api/me/job_seeker/experiences/update/")
		id, err := strconv.Atoi(path)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid experience id")
			return
		}

		var req model.Experience
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		existing, err := service.GetExperienceById(db, claims.UserID, id)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "experience not found or unauthorized access")
			return
		}
		merged := MergeExperience(*existing, req)

		req.ID = id
		if err := service.UpdateExperience(db, claims.UserID, &merged); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to update experience")
			return
		}
		response.JSON(w, http.StatusOK, map[string]string{"message": "experience updated"})
	}
}

func DeleteExperience(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		path := strings.TrimPrefix(r.URL.Path, "/api/me/job_seeker/experiences/delete/")
		path = strings.TrimSuffix(path, "/")

		id, err := strconv.Atoi(path)
		if err != nil || id <= 0 {
			response.Error(w, http.StatusBadRequest, "invalid experience id")
			return
		}

		existing, err := service.GetExperienceById(db, claims.UserID, id)
		if err != nil || existing == nil {
			response.Error(w, http.StatusNotFound, "experience not found or unauthorized access")
			return
		}

		if err := service.DeleteExperience(db, id, existing.JobSeekerID); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to delete experience")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"message": "experience deleted"})
	}
}

func MergeExperience(old, new model.Experience) model.Experience {
	merged := old

	if new.Title != "" {
		merged.Title = new.Title
	}
	if new.Description != "" {
		merged.Description = new.Description
	}
	if new.StartDate != nil {
		merged.StartDate = new.StartDate
	}
	if new.EndDate != nil {
		merged.EndDate = new.EndDate
	}
	return merged
}
