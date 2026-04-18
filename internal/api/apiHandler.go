package api

import (
	"encoding/json"
	"net/http"

	"assignment3/internal/services"
)

type APIHandler struct {
	teamService       *services.TeamService
	matchService      *services.MatchService
	standingsService  *services.StandingsService
	playerService     *services.PlayerService
	userService       *services.UserService
	authService       *services.AuthService
	commentService    *services.CommentService
	matchEventService *services.MatchEventService
	newsService        *services.NewsService
}

func NewAPIHandler(teamSvc *services.TeamService, matchSvc *services.MatchService,
	standingsSvc *services.StandingsService, playerSvc *services.PlayerService,
	userSvc *services.UserService, authSvc *services.AuthService,
	commentSvc *services.CommentService, matchEventSvc *services.MatchEventService,
	newsSvc *services.NewsService) *APIHandler {
	return &APIHandler{
		teamService:       teamSvc,
		matchService:      matchSvc,
		standingsService:  standingsSvc,
		playerService:     playerSvc,
		userService:       userSvc,
		authService:       authSvc,
		commentService:    commentSvc,
		matchEventService: matchEventSvc,
		newsService:       newsSvc,
	}
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}