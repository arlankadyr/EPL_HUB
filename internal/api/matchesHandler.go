package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"assignment3/internal/models"

	"github.com/gorilla/mux")

func (h *APIHandler) GetMatches(w http.ResponseWriter, r *http.Request) {
	matches, err := h.matchService.GetAllMatches()
	if err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, matches)
}

func (h *APIHandler) GetMatch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid match ID", http.StatusBadRequest)
		return
	}

	match, err := h.matchService.GetMatchByID(id)
	if err != nil {
		respondError(w, err.Error(), http.StatusNotFound)
		return
	}
	respondJSON(w, match)
}

func (h *APIHandler) CreateMatch(w http.ResponseWriter, r *http.Request) {
	var match models.Match
	if err := json.NewDecoder(r.Body).Decode(&match); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	createdMatch, err := h.matchService.CreateMatch(&match)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdMatch)
}

func (h *APIHandler) UpdateMatch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid match ID", http.StatusBadRequest)
		return
	}

	var match models.Match
	if err := json.NewDecoder(r.Body).Decode(&match); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	match.ID = id
	updatedMatch, err := h.matchService.UpdateMatch(&match)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, updatedMatch)
}

func (h *APIHandler) DeleteMatch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid match ID", http.StatusBadRequest)
		return
	}

	if err := h.matchService.DeleteMatch(id); err != nil {
		respondError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
