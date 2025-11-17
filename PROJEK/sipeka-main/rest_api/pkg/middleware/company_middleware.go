package middleware

import (
	"net/http"

	"sipeka/pkg/response"
)

func CompanyOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := GetUserFromContext(r)
		if claims == nil {
			response.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		if claims.Role != "company" {
			response.Error(w, http.StatusForbidden, "access restricted to company only")
			return
		}

		next.ServeHTTP(w, r)
	})
}
