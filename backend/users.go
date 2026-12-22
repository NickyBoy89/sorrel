package main

import (
	"database/sql"
	"errors"
	log "log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/NickyBoy89/sorrel/backend/internal/db"
)

const (
	EnrollmentActive = "active"
	EnrollmentPaused = "paused"

	userSelectColumns = "id, display_name, first_name, last_name, is_admin, enrollment_status, consent_accepted_at"
)

type User struct {
	Id                int        `json:"id"`
	DisplayName       string     `json:"display_name"`
	FirstName         string     `json:"first_name"`
	LastName          string     `json:"last_name"`
	IsAdmin           bool       `json:"is_admin"`
	EnrollmentStatus  string     `json:"enrollment_status"`
	ConsentAcceptedAt *time.Time `json:"consent_accepted_at,omitempty"`
}

func scanUser(scan func(dest ...any) error) (User, error) {
	var user User
	var isAdmin int
	var consent sql.NullTime
	if err := scan(
		&user.Id,
		&user.DisplayName,
		&user.FirstName,
		&user.LastName,
		&isAdmin,
		&user.EnrollmentStatus,
		&consent,
	); err != nil {
		return User{}, err
	}
	user.IsAdmin = isAdmin != 0
	if consent.Valid {
		acceptedAt := consent.Time
		user.ConsentAcceptedAt = &acceptedAt
	}
	return user, nil
}

func findUserByID(userID int) (User, error) {
	row := db.DB.QueryRow("SELECT "+userSelectColumns+" FROM users WHERE id = ?", userID)
	return scanUser(row.Scan)
}

func listAllUsers() ([]User, error) {
	rows, err := db.DB.Query("SELECT " + userSelectColumns + " FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		user, err := scanUser(rows.Scan)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func handleGetUser(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)

	if r.Method != http.MethodGet {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userId, err := strconv.Atoi(r.Form.Get("userId"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	requestedUser, err := findUserByID(userId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Unknown or invalid user id", http.StatusNotFound)
			return
		}
		log.Error("error finding user", "error", err)
		http.Error(w, "error getting user data", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, requestedUser)
}

func handleListUsers(w http.ResponseWriter, _ *http.Request) {
	setCORSHeaders(w)

	users, err := listAllUsers()
	if err != nil {
		log.Error("error reading users", "error", err)
		http.Error(w, "error listing users", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	user, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	_ = user

	users, err := listAllUsers()
	if err != nil {
		log.Error("error reading users", "error", err)
		http.Error(w, "error listing users", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	switch r.Method {
	case http.MethodGet:
		handleAdminListUsers(w, r)
	case http.MethodPost:
		handleAdminAddUser(w, r)
	default:
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
	}
}

func validName(value string) bool {
	trimmed := value
	return trimmed != "" && len([]rune(trimmed)) <= 100
}
