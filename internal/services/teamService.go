package services

import (
	"sort"
	"sync"
	"errors"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type TeamService struct {
	teamRepo      *store.TeamRepository
	playerRepo    *store.PlayerRepository
	standingsRepo *store.StandingsRepository
	matchRepo     *store.MatchRepository
}

func NewTeamService(teamRepo *store.TeamRepository, playerRepo *store.PlayerRepository,
	standingsRepo *store.StandingsRepository, matchRepo *store.MatchRepository) *TeamService {
	return &TeamService{
		teamRepo:      teamRepo,
		playerRepo:    playerRepo,
		standingsRepo: standingsRepo,
		matchRepo:     matchRepo,
	}
}

func (s *TeamService) GetAllTeams() ([]models.Team, error) {
	return s.teamRepo.GetAll()
}

func (s *TeamService) GetTeamByID(id int) (*models.Team, error) {
	if id <= 0 {
		return nil, errors.New("invalid team ID")
	}
	return s.teamRepo.GetByID(id)
}

func (s *TeamService) CreateTeam(team *models.Team) (*models.Team, error) {
	if team.Name == "" {
		return nil, errors.New("team name cannot be empty")
	}
	
	return s.teamRepo.Create(team)
}

func (s *TeamService) UpdateTeam(team *models.Team) (*models.Team, error) {
	if team.ID <= 0 {
		return nil, errors.New("invalid team ID")
	}
	if team.Name == "" {
		return nil, errors.New("team name cannot be empty")
	}
	
	_, err := s.teamRepo.GetByID(team.ID)
	if err != nil {
		return nil, errors.New("team not found")
	}
	
	return s.teamRepo.Update(team)
}

func (s *TeamService) DeleteTeam(id int) error {
	if id <= 0 {
		return errors.New("invalid team ID")
	}
	
	_, err := s.teamRepo.GetByID(id)
	if err != nil {
		return errors.New("team not found")
	}
	
	return s.teamRepo.Delete(id)
}

func (s *TeamService) CompareTeams(team1ID, team2ID int) (*models.TeamComparison, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error

	comparison := &models.TeamComparison{}

	wg.Add(6)

	go func() {
		defer wg.Done()
		team1, err := s.teamRepo.GetByID(team1ID)
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			return
		}
		comparison.Team1 = *team1
	}()

	go func() {
		defer wg.Done()
		team2, err := s.teamRepo.GetByID(team2ID)
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			return
		}
		comparison.Team2 = *team2
	}()

	go func() {
		defer wg.Done()
		stats1, err := s.standingsRepo.GetTeamStats(team1ID)
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			return
		}
		comparison.Team1Stats = *stats1
	}()

	go func() {
		defer wg.Done()
		stats2, err := s.standingsRepo.GetTeamStats(team2ID)
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			return
		}
		comparison.Team2Stats = *stats2
	}()

	go func() {
		defer wg.Done()
		players1, err := s.playerRepo.GetByTeam(team1ID)
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			return
		}
		sort.Slice(players1, func(i, j int) bool { return players1[i].Goals > players1[j].Goals })
		comparison.Team1Players = players1
	}()

	go func() {
		defer wg.Done()
		players2, err := s.playerRepo.GetByTeam(team2ID)
		if err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			return
		}
		sort.Slice(players2, func(i, j int) bool { return players2[i].Goals > players2[j].Goals })
		comparison.Team2Players = players2
	}()

	wg.Wait()

	if len(errs) > 0 {
		return nil, errs[0]
	}

	h2h, err := s.matchRepo.GetHeadToHead(team1ID, team2ID)
	if err != nil {
		return nil, err
	}
	comparison.HeadToHead = h2h

	return comparison, nil
}
