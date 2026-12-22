package main

import (
	"crypto/rand"
	"encoding/json"
	log "log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	inviteCodeLength     = 8
	inviteCodeTTL        = 15 * time.Minute
	inviteAlphabet       = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	invalidInviteMessage = "That invitation code is not valid or has expired. Please ask the administrator for a new one."
)

type Invite struct {
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

var inviteStore = struct {
	sync.Mutex
	codes map[string]time.Time
}{
	codes: make(map[string]time.Time),
}

func generateInviteCode() (string, error) {
	randomBytes := make([]byte, inviteCodeLength)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	var builder strings.Builder
	for _, value := range randomBytes {
		// len(inviteAlphabet) is 32, so masking with 31 is unbiased.
		builder.WriteByte(inviteAlphabet[int(value)&31])
	}
	return builder.String(), nil
}

func normalizeInviteCode(code string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), " ", ""))
}

func pruneExpiredInvitesLocked(now time.Time) {
	for code, expiresAt := range inviteStore.codes {
		if !expiresAt.After(now) {
			delete(inviteStore.codes, code)
		}
	}
}

func createInvite() (Invite, error) {
	inviteStore.Lock()
	defer inviteStore.Unlock()

	now := time.Now()
	pruneExpiredInvitesLocked(now)

	var code string
	for {
		generated, err := generateInviteCode()
		if err != nil {
			return Invite{}, err
		}
		if _, exists := inviteStore.codes[generated]; !exists {
			code = generated
			break
		}
	}

	expiresAt := now.Add(inviteCodeTTL)
	inviteStore.codes[code] = expiresAt
	return Invite{Code: code, ExpiresAt: expiresAt}, nil
}

func listInvites() []Invite {
	inviteStore.Lock()
	defer inviteStore.Unlock()

	now := time.Now()
	pruneExpiredInvitesLocked(now)

	invites := make([]Invite, 0, len(inviteStore.codes))
	for code, expiresAt := range inviteStore.codes {
		invites = append(invites, Invite{Code: code, ExpiresAt: expiresAt})
	}
	sort.Slice(invites, func(i, j int) bool {
		return invites[i].ExpiresAt.Before(invites[j].ExpiresAt)
	})
	return invites
}

func validateInvite(code string) (time.Time, bool) {
	code = normalizeInviteCode(code)
	inviteStore.Lock()
	defer inviteStore.Unlock()

	now := time.Now()
	pruneExpiredInvitesLocked(now)

	expiresAt, exists := inviteStore.codes[code]
	if !exists || !expiresAt.After(now) {
		return time.Time{}, false
	}
	return expiresAt, true
}

func consumeInvite(code string) bool {
	code = normalizeInviteCode(code)
	inviteStore.Lock()
	defer inviteStore.Unlock()

	now := time.Now()
	pruneExpiredInvitesLocked(now)

	expiresAt, exists := inviteStore.codes[code]
	if !exists || !expiresAt.After(now) {
		return false
	}
	delete(inviteStore.codes, code)
	return true
}

func handleCreateInvite(w http.ResponseWriter, r *http.Request) {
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

	invite, err := createInvite()
	if err != nil {
		log.Error("error generating invite code", "error", err)
		http.Error(w, "Could not create an invitation code. Please try again.", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, invite)
}

func handleListInvites(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := requireAdmin(w, r); !ok {
		return
	}

	writeJSON(w, http.StatusOK, listInvites())
}

func handleAdminInvites(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	switch r.Method {
	case http.MethodGet:
		handleListInvites(w, r)
	case http.MethodPost:
		handleCreateInvite(w, r)
	default:
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
	}
}

func handleValidateInvite(w http.ResponseWriter, r *http.Request) {
	if handlePreflight(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "wrong method", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "The invitation code could not be read.", http.StatusBadRequest)
		return
	}

	code := normalizeInviteCode(payload.Code)
	if len(code) != inviteCodeLength {
		http.Error(w, invalidInviteMessage, http.StatusBadRequest)
		return
	}

	expiresAt, valid := validateInvite(code)
	if !valid {
		http.Error(w, invalidInviteMessage, http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"valid":      true,
		"expires_at": expiresAt,
	})
}
