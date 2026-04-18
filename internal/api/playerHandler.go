package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"assignment3/internal/models"

	"github.com/gorilla/mux"
)

func (h *APIHandler) GetPlayers(w http.ResponseWriter, r *http.Request) {
	players, err := h.playerService.GetAllPlayers()
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, players)
}

func (h *APIHandler) GetPlayer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid player ID", http.StatusBadRequest)
		return
	}

	player, err := h.playerService.GetPlayerByID(id)
	if err != nil {
		respondError(w, err.Error(), http.StatusNotFound)
		return
	}
	respondJSON(w, player)
}

func (h *APIHandler) GetTeamPlayers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid team ID", http.StatusBadRequest)
		return
	}

	players, err := h.playerService.GetPlayersByTeam(teamID)
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, players)
}

func (h *APIHandler) CreatePlayer(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to create player", http.StatusForbidden)
		return
	}

	var player models.Player
	if err := json.NewDecoder(r.Body).Decode(&player); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdPlayer, err := h.playerService.CreatePlayer(&player)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdPlayer)
}

func (h *APIHandler) UpdatePlayer(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to update player", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid player ID", http.StatusBadRequest)
		return
	}

	var player models.Player
	if err := json.NewDecoder(r.Body).Decode(&player); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	player.ID = id
	updatedPlayer, err := h.playerService.UpdatePlayer(&player)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, updatedPlayer)
}

func (h *APIHandler) DeletePlayer(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleEditor && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions to delete player", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid player ID", http.StatusBadRequest)
		return
	}

	if err := h.playerService.DeletePlayer(id); err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}