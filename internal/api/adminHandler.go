package api

import (
	"net/http"

	"assignment3/internal/models"
)

func (h *APIHandler) GetAdminStats(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.getAuthClaimsFromRequest(w, r)
	if !ok {
		return
	}
	if claims.Role != models.RoleAdmin && claims.Role != models.RoleModerator {
		respondError(w, "insufficient permissions for admin stats", http.StatusForbidden)
		return
	}

	uCount, _ := h.userService.GetCount()
	mCount, _ := h.matchService.GetCount()
	pCount, _ := h.playerService.GetCount()
	nCount, _ := h.newsService.GetCount()

	adminCount, _ := h.userService.GetCountByRole(string(models.RoleAdmin))
	editorCount, _ := h.userService.GetCountByRole(string(models.RoleEditor))
	modCount, _ := h.userService.GetCountByRole(string(models.RoleModerator))
	commCount, _ := h.userService.GetCountByRole(string(models.RoleCommentator))
	userCount, _ := h.userService.GetCountByRole(string(models.RoleUser))

	stats := models.AdminStats{
		UsersCount:           uCount,
		MatchesCount:         mCount,
		PlayersCount:         pCount,
		NewsCount:            nCount,
		RoleAdminCount:       adminCount,
		RoleEditorCount:      editorCount,
		RoleModeratorCount:   modCount,
		RoleCommentatorCount: commCount,
		RoleUserCount:        userCount,
	}

	respondJSON(w, stats)
}
