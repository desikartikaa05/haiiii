package middleware

import (
	"net/http"
	"sipeka/pkg/response"
)

func OrganizationOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := GetUserFromContext(r)
		if claims == nil {
			response.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		
		if claims.Role != "user" && claims.Role != "admin" {
			response.Error(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}
