package apiserver

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"tasktracker/store"
)

func (s *ApiServer) RequireRole(requiredRole store.UserRole, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userId, ok := r.Context().Value(userIdKey).(int64)
		if !ok {
			WriteError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		role, err := s.store.Users.RoleByUserId(r.Context(), userId)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				WriteError(w, http.StatusUnauthorized, "Unauthorized")
				return
			}

			log.Printf("failed to fetch user role: %v", err)
			WriteError(w, http.StatusInternalServerError, "Internal server error")
			return
		}

		if role != requiredRole {
			WriteError(w, http.StatusForbidden, "Forbidden")
			return
		}

		next.ServeHTTP(w, r)
	})
}
