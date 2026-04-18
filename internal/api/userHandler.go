package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"assignment3/internal/models"

	"github.com/gorilla/mux"
)

func (h *APIHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleAdmin && claims.Role != models.RoleModerator {
		respondError(w, "insufficient permissions for user list", http.StatusForbidden)
		return
	}

	users, err := h.userService.GetAllUsers()
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Moderators can only see users with role "user"
	if claims.Role == models.RoleModerator {
		var filtered []models.User
		for _, u := range users {
			if u.Role == models.RoleUser {
				filtered = append(filtered, u)
			}
		}
		respondJSON(w, filtered)
		return
	}

	respondJSON(w, users)
}

func (h *APIHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		respondError(w, err.Error(), http.StatusNotFound)
		return
	}
	respondJSON(w, user)
}

func (h *APIHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdUser, err := h.userService.CreateUser(&user)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdUser)
}

func (h *APIHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}

	if claims.Role != models.RoleAdmin && claims.Role != models.RoleModerator {
		respondError(w, "insufficient permissions", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Fetch existing user to check permissions and preserve fields
	existingUser, err := h.userService.GetUserByID(id)
	if err != nil {
		respondError(w, "User not found", http.StatusNotFound)
		return
	}

	// Moderators restrictions
	if claims.Role == models.RoleModerator {
		// Can only edit 'user' role
		if existingUser.Role != models.RoleUser {
			respondError(w, "moderators can only edit simple users", http.StatusForbidden)
			return
		}
	}

	var payload models.User
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Update fields
	existingUser.Email = payload.Email
	existingUser.DisplayName = payload.DisplayName

	// Only Admin can change roles
	if claims.Role == models.RoleAdmin && payload.Role != "" {
		existingUser.Role = payload.Role
	}
	// Note: Password update logic is usually separate or handled here if sent.
	// For now, let's assume password isn't updated here or handled separately.
	// We are NOT updating password here to avoid hashing issues if not handled.

	updatedUser, err := h.userService.UpdateUser(existingUser)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, updatedUser)
}

func (h *APIHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}

	if claims.Role != models.RoleAdmin && claims.Role != models.RoleModerator {
		respondError(w, "insufficient permissions", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Fetch existing user to check permissions
	existingUser, err := h.userService.GetUserByID(id)
	if err != nil {
		respondError(w, "User not found", http.StatusNotFound)
		return
	}

	// Moderators restrictions
	if claims.Role == models.RoleModerator {
		if existingUser.Role != models.RoleUser {
			respondError(w, "moderators can only delete simple users", http.StatusForbidden)
			return
		}
	}

	if err := h.userService.DeleteUser(id); err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
