package handler

import (
	"encoding/json"
	// "log"
	"net/http"
	"sipeka/internal/model"
	"sipeka/internal/service"
	"sipeka/pkg/middleware"
	"sipeka/pkg/response"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetJobSeekerProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		js, err := service.GetJobSeekerProfile(db, claims.UserID)
		if err != nil {
			// log.Printf("error fetching profile for user_id=%d: %v", claims.UserID, err)
			response.Error(w, http.StatusInternalServerError, "failed to fetch profile")
			return
		}

		response.JSON(w, http.StatusOK, js)
	}
}

func UpdateJobSeekerProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		var req model.JobSeeker
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.UserID = claims.UserID

		existing, err := service.GetJobSeekerProfile(db, claims.UserID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to get existing profile")
			return
		}

		merged := MergeJobSeeker(*existing, req)

		err = service.UpdateJobSeekerProfile(db, merged)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to update profile")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"message": "profile updated successfully"})
	}
}

func MergeJobSeeker(old, new model.JobSeeker) model.JobSeeker {
	merged := old
	if new.FullName != "" {
		merged.FullName = new.FullName
	}
	if new.ProfileImgURL != "" {
		merged.ProfileImgURL = new.ProfileImgURL
	}
	if new.Phone != "" {
		merged.Phone = new.Phone
	}
	if new.Email != "" {
		merged.Email = new.Email
	}
	if new.City != "" {
		merged.City = new.City
	}
	if new.Province != "" {
		merged.Province = new.Province
	}
	if new.Summary != "" {
		merged.Summary = new.Summary
	}
	return merged
}
