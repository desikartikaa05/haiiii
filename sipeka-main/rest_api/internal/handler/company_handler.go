package handler

import (
	"encoding/json"
	"net/http"
	"sipeka/internal/model"
	"sipeka/internal/service"
	"sipeka/pkg/middleware"
	"sipeka/pkg/response"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetCompanyProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		company, err := service.GetCompanyProfile(db, claims.UserID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to fetch company profile")
			return
		}

		response.JSON(w, http.StatusOK, company)
	}
}

func UpdateCompanyProfile(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		var req model.Company
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.UserID = claims.UserID

		existing, err := service.GetCompanyProfile(db, claims.UserID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to get existing company profile")
			return
		}

		merged := MergeCompany(*existing, req)

		err = service.UpdateCompanyProfile(db, merged)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to update company profile")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"message": "company profile updated successfully"})
	}
}

func MergeCompany(old, new model.Company) model.Company {
	merged := old

	if new.CompanyName != "" {
		merged.CompanyName = new.CompanyName
	}
	if new.Description != "" {
		merged.Description = new.Description
	}
	if new.Website != "" {
		merged.Website = new.Website
	}
	if new.City != "" {
		merged.City = new.City
	}
	if new.Province != "" {
		merged.Province = new.Province
	}
	if new.ProfileImgURL != "" {
		merged.ProfileImgURL = new.ProfileImgURL
	}
	if new.CompanyFocus != "" {
		merged.CompanyFocus = new.CompanyFocus
	}

	return merged
}
