package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"assignment3/internal/models"

	"github.com/gorilla/mux"
)

type createCommentRequest struct {
	Content string `json:"content"`
}

func (h *APIHandler) GetMatchComments(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	matchID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid match ID", http.StatusBadRequest)
		return
	}

	comments, err := h.commentService.GetCommentsForMatch(matchID)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}
	respondJSON(w, comments)
}

func (h *APIHandler) CreateMatchComment(w http.ResponseWriter, r *http.Request) {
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

	var req createCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	comment, err := h.commentService.AddComment(matchID, claims.UserID, req.Content)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, comment)
}

func (h *APIHandler) DeleteMatchComment(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	comment, err := h.commentService.GetCommentByID(id)
	if err != nil {
		respondError(w, "Comment not found", http.StatusNotFound)
		return
	}

	// Permission check: Author, Moderator, Admin, or Commentator
	if comment.UserID != claims.UserID && claims.Role != models.RoleModerator && claims.Role != models.RoleAdmin && claims.Role != models.RoleCommentator {
		respondError(w, "insufficient permissions to delete comment", http.StatusForbidden)
		return
	}

	if err := h.commentService.DeleteComment(id); err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *APIHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}

	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	comment, err := h.commentService.GetCommentByID(id)
	if err != nil {
		respondError(w, "Comment not found", http.StatusNotFound)
		return
	}

	// Permission: Author, Moderator, Admin, or Commentator
	if comment.UserID != claims.UserID && claims.Role != models.RoleModerator && claims.Role != models.RoleAdmin && claims.Role != models.RoleCommentator {
		respondError(w, "insufficient permissions to edit comment", http.StatusForbidden)
		return
	}

	var req createCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	updatedComment, err := h.commentService.UpdateComment(id, req.Content)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, updatedComment)
}

func (h *APIHandler) GetNewsComments(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	newsID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid news ID", http.StatusBadRequest)
		return
	}

	comments, err := h.commentService.GetCommentsForNews(newsID)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}
	respondJSON(w, comments)
}

func (h *APIHandler) CreateNewsComment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	newsID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondError(w, "Invalid news ID", http.StatusBadRequest)
		return
	}

	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}

	var req createCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	comment, err := h.commentService.AddNewsComment(newsID, claims.UserID, req.Content)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, comment)
}


