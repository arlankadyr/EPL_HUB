package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"assignment3/internal/models"

	"github.com/gorilla/mux"
)

func (h *APIHandler) GetTeams(w http.ResponseWriter, r *http.Request) {
	teams, err := h.teamService.GetAllTeams()
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, teams)
}

func (h *APIHandler) GetTeamByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid team ID", http.StatusBadRequest)
		return
	}

	team, err := h.teamService.GetTeamByID(id)
	if err != nil {
		respondError(w, err.Error(), http.StatusNotFound)
		return
	}
	respondJSON(w, team)
}

func (h *APIHandler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to create team", http.StatusForbidden)
		return
	}

	var team models.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdTeam, err := h.teamService.CreateTeam(&team)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdTeam)
}

func (h *APIHandler) UpdateTeam(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to update team", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid team ID", http.StatusBadRequest)
		return
	}

	var team models.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	team.ID = id
	updatedTeam, err := h.teamService.UpdateTeam(&team)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, updatedTeam)
}

func (h *APIHandler) DeleteTeam(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to delete team", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid team ID", http.StatusBadRequest)
		return
	}

	if err := h.teamService.DeleteTeam(id); err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *APIHandler) CompareTeams(w http.ResponseWriter, r *http.Request) {
	team1ID, err := strconv.Atoi(r.URL.Query().Get("team1"))
	if err != nil {
		respondError(w, "Invalid team1 ID", http.StatusBadRequest)
		return
	}

	team2ID, err := strconv.Atoi(r.URL.Query().Get("team2"))
	if err != nil {
		respondError(w, "Invalid team2 ID", http.StatusBadRequest)
		return
	}

	comparison, err := h.teamService.CompareTeams(team1ID, team2ID)
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, comparison)
}
