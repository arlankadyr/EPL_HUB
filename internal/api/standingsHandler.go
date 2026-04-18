package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"assignment3/internal/models"

	"github.com/gorilla/mux"
)

func (h *APIHandler) GetStandings(w http.ResponseWriter, r *http.Request) {
	standings, err := h.standingsService.GetStandings()
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, standings)
}

func (h *APIHandler) CreateStanding(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to create standing", http.StatusForbidden)
		return
	}

	var entry models.LeagueTableEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdEntry, err := h.standingsService.CreateStanding(&entry)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdEntry)
}

func (h *APIHandler) UpdateStanding(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to update standing", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	teamID, err := strconv.Atoi(vars["teamId"])
	if err != nil {
		respondError(w, "Invalid team ID", http.StatusBadRequest)
		return
	}

	var entry models.LeagueTableEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	entry.TeamID = teamID
	updatedEntry, err := h.standingsService.UpdateStanding(&entry)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, updatedEntry)
}

func (h *APIHandler) DeleteStanding(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to delete standing", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	teamID, err := strconv.Atoi(vars["teamId"])
	if err != nil {
		respondError(w, "Invalid team ID", http.StatusBadRequest)
		return
	}

	if err := h.standingsService.DeleteStanding(teamID); err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}