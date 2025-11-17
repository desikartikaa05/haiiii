package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"sipeka/internal/model"
	"sipeka/internal/service"
	"sipeka/pkg/middleware"
	"sipeka/pkg/response"

	"github.com/jackc/pgx/v5/pgxpool"
)

func parseEducationID(path string) (int, *response.Result) {
	cleanPath := strings.TrimSuffix(strings.TrimPrefix(path, "/api/me/job_seeker/educations/delete/"), "/")
	id, err := strconv.Atoi(cleanPath)
	if err != nil || id <= 0 {
		return 0, &response.Result{Error: "invalid education id", Code: http.StatusBadRequest}
	}
	return id, nil
}

func MergeEducation(old, new model.Education) model.Education {
	return model.Education{
		ID:          old.ID,
		JobSeekerID: old.JobSeekerID,
		SchoolName:  or(new.SchoolName, old.SchoolName),
		Major:       or(new.Major, old.Major),
		Description: or(new.Description, old.Description),
		StartDate:   or(new.StartDate, old.StartDate),
		EndDate:     or(new.EndDate, old.EndDate),
	}
}

func or[T comparable](newVal, oldVal T) T {
	var zero T
	if newVal != zero {
		return newVal
	}
	return oldVal
}

type (
	EducationService func(db *pgxpool.Pool, userID, educationID int, education *model.Education) error
	Result           = *response.Result
)

func withErrorHandling(handler func(w http.ResponseWriter, r *http.Request) Result) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if result := handler(w, r); result != nil {
			response.Error(w, result.Code, result.Error)
		}
	}
}

func GetEducations(db *pgxpool.Pool) http.HandlerFunc {
	return withErrorHandling(func(w http.ResponseWriter, r *http.Request) Result {
		claims := middleware.GetUserFromContext(r)

		data, err := service.GetEducations(db, claims.UserID)
		if err != nil {
			return &response.Result{Error: "failed to fetch educations", Code: http.StatusInternalServerError}
		}

		response.JSON(w, http.StatusOK, data)
		return nil
	})
}

func CreateEducation(db *pgxpool.Pool) http.HandlerFunc {
	return withErrorHandling(func(w http.ResponseWriter, r *http.Request) Result {
		claims := middleware.GetUserFromContext(r)

		var req model.Education
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return &response.Result{Error: "invalid request body", Code: http.StatusBadRequest}
		}

		if err := service.CreateEducation(db, claims.UserID, &req); err != nil {
			return &response.Result{Error: "failed to create education", Code: http.StatusInternalServerError}
		}

		response.JSON(w, http.StatusCreated, map[string]string{"message": "education created"})
		return nil
	})
}

func UpdateEducation(db *pgxpool.Pool) http.HandlerFunc {
	return withErrorHandling(func(w http.ResponseWriter, r *http.Request) Result {
		claims := middleware.GetUserFromContext(r)

		path := strings.TrimPrefix(r.URL.Path, "/api/me/job_seeker/educations/update/")
		id, err := strconv.Atoi(path)
		if err != nil {
			return &response.Result{Error: "invalid education id", Code: http.StatusBadRequest}
		}

		var req model.Education
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return &response.Result{Error: "invalid request body", Code: http.StatusBadRequest}
		}

		existing, err := service.GetEducationById(db, claims.UserID, id)
		if err != nil {
			return &response.Result{Error: "education not found or unauthorized access", Code: http.StatusInternalServerError}
		}

		merged := MergeEducation(*existing, req)

		if err := service.UpdateEducation(db, claims.UserID, &merged); err != nil {
			return &response.Result{Error: "failed to update education", Code: http.StatusInternalServerError}
		}

		response.JSON(w, http.StatusOK, map[string]string{"message": "education updated"})
		return nil
	})
}

func DeleteEducation(db *pgxpool.Pool) http.HandlerFunc {
	return withErrorHandling(func(w http.ResponseWriter, r *http.Request) Result {
		claims := middleware.GetUserFromContext(r)

		id, result := parseEducationID(r.URL.Path)
		if result != nil {
			return result
		}

		existing, err := service.GetEducationById(db, claims.UserID, id)
		if err != nil || existing == nil {
			return &response.Result{Error: "education not found or unauthorized access", Code: http.StatusNotFound}
		}

		if err := service.DeleteEducation(db, id, existing.JobSeekerID); err != nil {
			return &response.Result{Error: "failed to delete education", Code: http.StatusInternalServerError}
		}

		response.JSON(w, http.StatusOK, map[string]string{"message": "education deleted"})
		return nil
	})
}
