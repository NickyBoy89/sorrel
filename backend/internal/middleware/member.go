package middleware

import (
	"database/sql"
	"errors"
	log "log/slog"
	"net/http"

	"github.com/NickyBoy89/sorrel/backend/internal/auth"
	"github.com/NickyBoy89/sorrel/backend/internal/db"
	"github.com/NickyBoy89/sorrel/backend/internal/httpapi"
)

// MemberAuthMiddleware protects routes that require a signed-in member session.
type MemberAuthMiddleware interface {
	RequireMember(handler http.Handler) http.HandlerFunc
}

// SessionMemberAuth validates the bearer token stored in the sessions table.
type SessionMemberAuth struct{}

func (*SessionMemberAuth) RequireMember(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if httpapi.HandlePreflight(w, r) {
			return
		}

		token := auth.BearerToken(r)
		if token == "" {
			http.Error(w, "Please sign in to continue.", http.StatusUnauthorized)
			return
		}

		var status string
		err := db.DB.QueryRow(
			`SELECT users.enrollment_status
			 FROM sessions
			 INNER JOIN users ON users.id = sessions.user_id
			 WHERE sessions.token = ?`,
			token,
		).Scan(&status)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				log.Error("error reading member session", "error", err)
			}
			http.Error(w, "Please sign in to continue.", http.StatusUnauthorized)
			return
		}

		if status != "active" {
			http.Error(w, "This account is paused. Please contact the administrator.", http.StatusForbidden)
			return
		}

		handler.ServeHTTP(w, r)
	}
}

// NoMemberAuth is used by tests that exercise handlers without a live session.
type NoMemberAuth struct{}

func (*NoMemberAuth) RequireMember(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if httpapi.HandlePreflight(w, r) {
			return
		}
		handler.ServeHTTP(w, r)
	}
}
