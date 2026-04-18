package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"assignment3/internal/services"
)

func (h *APIHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input services.RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := h.authService.Register(&input)
	if err != nil {
		log.Printf("Registration error: %v", err)
		respondError(w, "Could not register user: "+err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, map[string]interface{}{
		"user":    user,
		"message": "verification code sent to email",
	})
}

func (h *APIHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	type verifyRequest struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}

	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := h.authService.VerifyCode(req.Email, req.Code)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}
	respondJSON(w, user)
}

func (h *APIHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input services.LoginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	token, user, err := h.authService.Login(&input)
	if err != nil {
		respondError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	respondJSON(w, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

func extractBearerToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

func (h *APIHandler) DebugTime(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	respondJSON(w, map[string]interface{}{
		"server_time": now.Format("15:04:05"),
		"hhmm":        now.Format("1504"),
		"timezone":    now.Location().String(),
	})
}

func (h *APIHandler) getAuthClaimsFromRequest(w http.ResponseWriter, r *http.Request) (*services.AuthClaims, bool) {
	tokenStr := extractBearerToken(r)
	if tokenStr == "" {
		respondError(w, "missing Authorization Bearer token", http.StatusUnauthorized)
		return nil, false
	}

	claims, err := h.authService.ParseToken(tokenStr)
	if err != nil {
		respondError(w, "invalid token", http.StatusUnauthorized)
		return nil, false
	}
	return claims, true
}
