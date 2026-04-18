package main

import (
	"fmt"
	"log"
	"net/http"

	"assignment3/internal/api"
	"assignment3/internal/connection"
	"assignment3/internal/models"
	"assignment3/internal/services"
	"assignment3/internal/store"

	"bufio"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

func loadEnv() {
	file, err := os.Open(".env")
	if err != nil {
		log.Println("No .env file found, relying on system environment variables")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			os.Setenv(key, value)
		}
	}
}

func main() {
	loadEnv()

	db, err := connection.GetDB()
	if err != nil {
		log.Fatal(err)
	}

	teamRepo := store.NewTeamRepository(db)
	playerRepo := store.NewPlayerRepository(db)
	matchRepo := store.NewMatchRepository(db)
	standingsRepo := store.NewStandingsRepository(db)
	userRepo := store.NewUserRepository(db)
	commentRepo := store.NewCommentRepository(db)
	matchEventRepo := store.NewMatchEventRepository(db)
	newsRepo := store.NewNewsRepository(db)

	teamService := services.NewTeamService(teamRepo, playerRepo, standingsRepo, matchRepo)
	matchService := services.NewMatchService(matchRepo)
	standingsService := services.NewStandingsService(standingsRepo)
	playerService := services.NewPlayerService(playerRepo)
	userService := services.NewUserService(userRepo)
	authService := services.NewAuthService(userRepo, "dev-secret-change-me")
	commentService := services.NewCommentService(commentRepo)
	matchEventService := services.NewMatchEventService(matchEventRepo)
	newsService := services.NewNewsService(newsRepo)

	apiHandler := api.NewAPIHandler(teamService, matchService, standingsService, playerService, userService, authService, commentService, matchEventService, newsService)

	r := mux.NewRouter()

	r.HandleFunc("/api/teams", apiHandler.GetTeams).Methods("GET")
	r.HandleFunc("/api/teams", apiHandler.CreateTeam).Methods("POST")
	r.HandleFunc("/api/teams/compare", apiHandler.CompareTeams).Methods("GET")
	r.HandleFunc("/api/teams/{id}", apiHandler.GetTeamByID).Methods("GET")
	r.HandleFunc("/api/teams/{id}", apiHandler.UpdateTeam).Methods("PUT")
	r.HandleFunc("/api/teams/{id}", apiHandler.DeleteTeam).Methods("DELETE")
	r.HandleFunc("/api/teams/{id}/players", apiHandler.GetTeamPlayers).Methods("GET")

	r.HandleFunc("/api/players", apiHandler.GetPlayers).Methods("GET")
	r.HandleFunc("/api/players", apiHandler.CreatePlayer).Methods("POST")
	r.HandleFunc("/api/players/{id}", apiHandler.GetPlayer).Methods("GET")
	r.HandleFunc("/api/players/{id}", apiHandler.UpdatePlayer).Methods("PUT")
	r.HandleFunc("/api/players/{id}", apiHandler.DeletePlayer).Methods("DELETE")

	r.HandleFunc("/api/matches", apiHandler.GetMatches).Methods("GET")
	r.HandleFunc("/api/matches", apiHandler.CreateMatch).Methods("POST")
	r.HandleFunc("/api/matches/{id}", apiHandler.GetMatch).Methods("GET")
	r.HandleFunc("/api/matches/{id}", apiHandler.UpdateMatch).Methods("PUT")
	r.HandleFunc("/api/matches/{id}", apiHandler.DeleteMatch).Methods("DELETE")
	r.HandleFunc("/api/matches/{id}/events", apiHandler.GetMatchEvents).Methods("GET")
	r.HandleFunc("/api/matches/{id}/events", apiHandler.CreateMatchEvent).Methods("POST")
	r.HandleFunc("/api/events/{id}", apiHandler.UpdateMatchEvent).Methods("PUT")
	r.HandleFunc("/api/events/{id}", apiHandler.DeleteMatchEvent).Methods("DELETE")
	r.HandleFunc("/api/matches/{id}/comments", apiHandler.GetMatchComments).Methods("GET")
	r.HandleFunc("/api/matches/{id}/comments", apiHandler.CreateMatchComment).Methods("POST")
	r.HandleFunc("/api/admin/stats", apiHandler.GetAdminStats).Methods("GET")
	r.HandleFunc("/api/comments/{id}", apiHandler.DeleteMatchComment).Methods("DELETE")
	r.HandleFunc("/api/comments/{id}", apiHandler.UpdateComment).Methods("PUT")

	r.HandleFunc("/api/standings", apiHandler.GetStandings).Methods("GET")
	r.HandleFunc("/api/standings", apiHandler.CreateStanding).Methods("POST")
	r.HandleFunc("/api/standings/{teamId}", apiHandler.UpdateStanding).Methods("PUT")
	r.HandleFunc("/api/standings/{teamId}", apiHandler.DeleteStanding).Methods("DELETE")

	r.HandleFunc("/api/auth/register", apiHandler.Register).Methods("POST")
	r.HandleFunc("/api/auth/login", apiHandler.Login).Methods("POST")
	r.HandleFunc("/api/auth/verify", apiHandler.VerifyEmail).Methods("POST")
	r.HandleFunc("/api/debug/time", apiHandler.DebugTime).Methods("GET")

	r.HandleFunc("/api/news", apiHandler.GetNewsList).Methods("GET")
	r.HandleFunc("/api/news/{id}", apiHandler.GetNews).Methods("GET")
	r.HandleFunc("/api/news", apiHandler.CreateNews).Methods("POST")
	r.HandleFunc("/api/news/{id}/comments", apiHandler.GetNewsComments).Methods("GET")
	r.HandleFunc("/api/news/{id}/comments", apiHandler.CreateNewsComment).Methods("POST")
	r.HandleFunc("/api/news/{id}", apiHandler.UpdateNews).Methods("PUT")
	r.HandleFunc("/api/news/{id}", apiHandler.DeleteNews).Methods("DELETE")

	r.HandleFunc("/api/users", apiHandler.GetUsers).Methods("GET")
	r.HandleFunc("/api/users", apiHandler.CreateUser).Methods("POST")
	r.HandleFunc("/api/users/{id}", apiHandler.GetUser).Methods("GET")
	r.HandleFunc("/api/users/{id}", apiHandler.UpdateUser).Methods("PUT")
	r.HandleFunc("/api/users/{id}", apiHandler.DeleteUser).Methods("DELETE")

	fileServer := http.FileServer(http.Dir("./web"))
	r.PathPrefix("/").Handler(fileServer)

	logMagicEmails()

	fmt.Println("EPL Hub API Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func logMagicEmails() {
	fmt.Println("Staff Magic Emails (Domain: epl-hub.com)")
	hhmm := time.Now().Format("1504")
	roles := []models.Role{models.RoleAdmin, models.RoleEditor, models.RoleModerator, models.RoleCommentator}

	for _, role := range roles {
		magicEmail := fmt.Sprintf("%s-%s@epl-hub.com", role, hhmm)
		fmt.Printf("Role [%-11s]: %s\n", role, magicEmail)
	}
	fmt.Println("-------------------------------------------------------")
}
