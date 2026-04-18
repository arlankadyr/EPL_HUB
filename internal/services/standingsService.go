package services

import (
	"errors"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type StandingsService struct {
	standingsRepo *store.StandingsRepository
}

func NewStandingsService(standingsRepo *store.StandingsRepository) *StandingsService {
	return &StandingsService{standingsRepo: standingsRepo}
}

func (s *StandingsService) GetStandings() ([]models.LeagueTableEntry, error) {
	return s.standingsRepo.GetStandings()
}

func (s *StandingsService) GetTeamStats(teamID int) (*models.LeagueTableEntry, error) {
	if teamID <= 0 {
		return nil, errors.New("invalid team ID")
	}
	return s.standingsRepo.GetTeamStats(teamID)
}

func (s *StandingsService) CreateStanding(entry *models.LeagueTableEntry) (*models.LeagueTableEntry, error) {
	if entry.TeamID <= 0 {
		return nil, errors.New("invalid team ID")
	}
	
	return s.standingsRepo.Create(entry)
}

func (s *StandingsService) UpdateStanding(entry *models.LeagueTableEntry) (*models.LeagueTableEntry, error) {
	if entry.TeamID <= 0 {
		return nil, errors.New("invalid team ID")
	}
	
	_, err := s.standingsRepo.GetTeamStats(entry.TeamID)
	if err != nil {
		return nil, errors.New("standing entry not found")
	}
	
	return s.standingsRepo.Update(entry)
}

func (s *StandingsService) DeleteStanding(teamID int) error {
	if teamID <= 0 {
		return errors.New("invalid team ID")
	}
	
	_, err := s.standingsRepo.GetTeamStats(teamID)
	if err != nil {
		return errors.New("standing entry not found")
	}
	
	return s.standingsRepo.Delete(teamID)
}