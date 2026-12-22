package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	log "log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NickyBoy89/sorrel/backend/internal/db"
)

type AuthResponse struct {
	User         User   `json:"user"`
	SessionToken string `json:"session_token"`
}

func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func createSession(userID int) (string, error) {
	token, err := generateSessionToken()
	if err != nil {
		return "", err
	}
	if _, err := db.DB.Exec(
		"INSERT INTO sessions (token, user_id, created_at) VALUES (?, ?, ?)",
		token,
		userID,
		time.Now(),
	); err != nil {
		return "", err
	}
	return token, nil
}

func bearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return ""
	}
	const prefix = "Bearer "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(header[len(prefix):])
}

func userFromRequest(r *http.Request) (User, error) {
	token := bearerToken(r)
	if token == "" {
		return User{}, errors.New("missing session token")
	}
	row := db.DB.QueryRow(
		"SELECT "+userSelectColumns+" FROM users JOIN sessions ON sessions.user_id = users.id WHERE sessions.token = ?",
		token,
	)
	return scanUser(row.Scan)
}

func requireAdmin(w http.ResponseWriter, r *http.Request) (User, bool) {
	user, err := userFromRequest(r)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Error("error reading session", "error", err)
		}
		http.Error(w, "Please sign in to continue.", http.StatusUnauthorized)
		return User{}, false
	}
	if user.EnrollmentStatus != EnrollmentActive {
		http.Error(w, "This account is paused. Please contact the administrator.", http.StatusForbidden)
		return User{}, false
	}
	if !user.IsAdmin {
		http.Error(w, "Administrator access is required.", http.StatusForbidden)
		return User{}, false
	}
	return user, true
}

func countUsers() (int, error) {
	var count int
	err := db.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	return count, err
}

func insertUser(firstName, lastName string, isAdmin bool, consentAcceptedAt time.Time) (int, error) {
	displayName := strings.TrimSpace(firstName + " " + lastName)
	adminFlag := 0
	if isAdmin {
		adminFlag = 1
	}
	result, err := db.DB.Exec(
		`INSERT INTO users
			(display_name, first_name, last_name, is_admin, enrollment_status, consent_accepted_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
		displayName,
		firstName,
		lastName,
		adminFlag,
		EnrollmentActive,
		consentAcceptedAt,
	)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func validateNewMember(firstName, lastName string, consent bool) (string, string, string) {
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)

	if !validName(firstName) {
		return "", "", "Enter a first name."
	}
	if !validName(lastName) {
		return "", "", "Enter a last name."
	}
	if !consent {
		return "", "", "Please agree to the permissions to continue."
	}
	return firstName, lastName, ""
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		InviteCode string `json:"invite_code"`
		FirstName  string `json:"first_name"`
		LastName   string `json:"last_name"`
		Consent    bool   `json:"consent"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "The sign-up details could not be read.", http.StatusBadRequest)
		return
	}

	firstName, lastName, validationError := validateNewMember(payload.FirstName, payload.LastName, payload.Consent)
	if validationError != "" {
		http.Error(w, validationError, http.StatusBadRequest)
		return
	}

	code := normalizeInviteCode(payload.InviteCode)
	if _, valid := validateInvite(code); !valid {
		http.Error(w, invalidInviteMessage, http.StatusBadRequest)
		return
	}
	if !consumeInvite(code) {
		http.Error(w, invalidInviteMessage, http.StatusBadRequest)
		return
	}

	existingUsers, err := countUsers()
	if err != nil {
		log.Error("error counting users", "error", err)
		http.Error(w, "Could not create the account. Please try again.", http.StatusInternalServerError)
		return
	}

	userID, err := insertUser(firstName, lastName, existingUsers == 0, time.Now())
	if err != nil {
		log.Error("error creating user", "error", err)
		http.Error(w, "Could not create the account. Please try again.", http.StatusInternalServerError)
		return
	}

	sessionToken, err := createSession(userID)
	if err != nil {
		log.Error("error creating session", "error", err)
		http.Error(w, "Could not start your session. Please sign in.", http.StatusInternalServerError)
		return
	}

	user, err := findUserByID(userID)
	if err != nil {
		log.Error("error loading new user", "error", err)
		http.Error(w, "Could not create the account. Please try again.", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, AuthResponse{User: user, SessionToken: sessionToken})
}

func handleMemberLogin(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		LastName string `json:"last_name"`
		MemberID int    `json:"member_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "The sign-in details could not be read.", http.StatusBadRequest)
		return
	}

	lastName := strings.TrimSpace(payload.LastName)
	if lastName == "" || payload.MemberID <= 0 {
		http.Error(w, "Enter your last name and member ID.", http.StatusBadRequest)
		return
	}

	user, err := findUserByID(payload.MemberID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "We could not find an account with that last name and member ID.", http.StatusUnauthorized)
			return
		}
		log.Error("error finding user for login", "error", err)
		http.Error(w, "Could not sign in. Please try again.", http.StatusInternalServerError)
		return
	}

	storedLastName := strings.TrimSpace(user.LastName)
	if storedLastName == "" {
		storedLastName = strings.TrimSpace(user.DisplayName)
	}
	if !strings.EqualFold(storedLastName, lastName) {
		http.Error(w, "We could not find an account with that last name and member ID.", http.StatusUnauthorized)
		return
	}

	if user.EnrollmentStatus != EnrollmentActive {
		http.Error(w, "This account is paused. Please contact the administrator.", http.StatusForbidden)
		return
	}

	sessionToken, err := createSession(user.Id)
	if err != nil {
		log.Error("error creating session", "error", err)
		http.Error(w, "Could not sign in. Please try again.", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, AuthResponse{User: user, SessionToken: sessionToken})
}

func handleMemberLogout(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	token := bearerToken(r)
	if token != "" {
		if _, err := db.DB.Exec("DELETE FROM sessions WHERE token = ?", token); err != nil {
			log.Error("error deleting session", "error", err)
			http.Error(w, "Could not sign out. Please try again.", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleMemberMe(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	user, err := userFromRequest(r)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Error("error reading session", "error", err)
		}
		http.Error(w, "Please sign in to continue.", http.StatusUnauthorized)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func handleAdminAddUser(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	var payload struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Consent   bool   `json:"consent"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "The details could not be read.", http.StatusBadRequest)
		return
	}

	firstName, lastName, validationError := validateNewMember(payload.FirstName, payload.LastName, payload.Consent)
	if validationError != "" {
		http.Error(w, validationError, http.StatusBadRequest)
		return
	}

	userID, err := insertUser(firstName, lastName, false, time.Now())
	if err != nil {
		log.Error("error creating user", "error", err)
		http.Error(w, "Could not create the account. Please try again.", http.StatusInternalServerError)
		return
	}

	user, err := findUserByID(userID)
	if err != nil {
		log.Error("error loading created user", "error", err)
		http.Error(w, "Could not create the account. Please try again.", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func handleAdminSetUserStatus(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPatch {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	admin, ok := requireAdmin(w, r)
	if !ok {
		return
	}

	userID, err := strconv.Atoi(r.PathValue("userId"))
	if err != nil {
		http.Error(w, "Invalid member ID.", http.StatusBadRequest)
		return
	}

	var payload struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "The status update could not be read.", http.StatusBadRequest)
		return
	}
	if payload.Status != EnrollmentActive && payload.Status != EnrollmentPaused {
		http.Error(w, "Status must be either active or paused.", http.StatusBadRequest)
		return
	}
	if userID == admin.Id && payload.Status == EnrollmentPaused {
		http.Error(w, "You cannot pause your own account.", http.StatusBadRequest)
		return
	}

	result, err := db.DB.Exec("UPDATE users SET enrollment_status = ? WHERE id = ?", payload.Status, userID)
	if err != nil {
		log.Error("error updating user status", "error", err)
		http.Error(w, "Could not update the account. Please try again.", http.StatusInternalServerError)
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		log.Error("error reading update result", "error", err)
		http.Error(w, "Could not update the account. Please try again.", http.StatusInternalServerError)
		return
	}
	if affected == 0 {
		http.Error(w, "That member could not be found.", http.StatusNotFound)
		return
	}
	if payload.Status == EnrollmentPaused {
		if _, err := db.DB.Exec("DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
			log.Error("error clearing paused user sessions", "error", err)
		}
	}

	user, err := findUserByID(userID)
	if err != nil {
		log.Error("error loading updated user", "error", err)
		http.Error(w, "Could not update the account. Please try again.", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
