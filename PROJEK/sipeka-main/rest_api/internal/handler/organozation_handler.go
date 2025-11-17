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

func CreateOrganization(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		var req model.Organization
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.UserID = claims.UserID

		if err := service.CreateOrganization(db, req); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to create organization")
			return
		}
		response.JSON(w, http.StatusCreated, map[string]string{"message": "organization created"})
	}
}

func GetOrganizations(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)

		out, err := service.GetUserOrganizations(db, claims.UserID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to fetch organizations")
			return
		}
		response.JSON(w, http.StatusOK, out)
	}
}

func UpdateOrganization(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		var req model.Organization
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.UserID = claims.UserID

		if err := service.UpdateOrganization(db, req); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to update organization")
			return
		}
		response.JSON(w, http.StatusOK, map[string]string{"message": "organization updated"})
	}
}

func DeleteOrganization(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))

		if err := service.DeleteOrganization(db, id, claims.UserID); err != nil {
			response.Error(w, http.StatusInternalServerError, "failed to delete organization")
			return
		}
		response.JSON(w, http.StatusOK, map[string]string{"message": "organization deleted"})
	}
}

func GetOrganizationTree(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := middleware.GetUserFromContext(r)
		out, err := service.GetOrgTree(db, claims.UserID) 
		if err != nil {
			out2, err2 := service.GetOrgTree(db, claims.UserID)
			if err2 != nil {
				response.Error(w, http.StatusInternalServerError, "failed to build org tree")
				return
			}
			response.JSON(w, http.StatusOK, out2)
			return
		}
		response.JSON(w, http.StatusOK, out)
	}
}
