package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"assignment3/internal/models"

	"github.com/gorilla/mux"
)

type createEventRequest struct {
	Type    string `json:"type"`  
	Content string `json:"content"`   
	Minute  int    `json:"minute"`
}

func (h *APIHandler) GetMatchEvents(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	matchID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid match ID", http.StatusBadRequest)
		return
	}

	events, err := h.matchEventService.GetEventsForMatch(matchID)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}
	respondJSON(w, events)
}

func (h *APIHandler) CreateMatchEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	matchID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid match ID", http.StatusBadRequest)
		return
	}

	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}

	var req createEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	switch req.Type {
	case "text", "goal":
		if claims.Role != models.RoleCommentator && claims.Role != models.RoleAdmin {
			respondError(w, "insufficient permissions for live match events", http.StatusForbidden)
			return
		}
	default:
		respondError(w, "unsupported event type", http.StatusBadRequest)
		return
	}

	ev, err := h.matchEventService.AddEvent(matchID, claims.UserID, req.Type, req.Content, req.Minute)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, ev)
}

func (h *APIHandler) UpdateMatchEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleCommentator && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions", http.StatusForbidden)
		return
	}

	var req createEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ev, err := h.matchEventService.UpdateEvent(id, req.Content, req.Minute)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}
	respondJSON(w, ev)
}

func (h *APIHandler) DeleteMatchEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid event ID", http.StatusBadRequest)
		return
	}

	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleCommentator && claims.Role != models.RoleAdmin {
		respondError(w, "insufficient permissions", http.StatusForbidden)
		return
	}

	if err := h.matchEventService.DeleteEvent(id); err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

