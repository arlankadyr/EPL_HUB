package services

import (
	"errors"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type MatchService struct {
	matchRepo *store.MatchRepository
}

func NewMatchService(matchRepo *store.MatchRepository) *MatchService {
	return &MatchService{matchRepo: matchRepo}
}

func (s *MatchService) GetAllMatches() ([]models.Match, error) {
	return s.matchRepo.GetAll()
}

func (s *MatchService) GetMatchByID(id int) (*models.Match, error) {
	if id <= 0 {
		return nil, errors.New("invalid match ID")
	}
	return s.matchRepo.GetByID(id)
}

func (s *MatchService) CreateMatch(match *models.Match) (*models.Match, error) {
	if match.HomeTeamID <= 0 || match.AwayTeamID <= 0 {
		return nil, errors.New("invalid team IDs")
	}
	if match.HomeTeamID == match.AwayTeamID {
		return nil, errors.New("home and away teams cannot be the same")
	}
	
	return s.matchRepo.Create(match)
}


func (s *MatchService) UpdateMatch(match *models.Match) (*models.Match, error) {
	if match.ID <= 0 {
		return nil, errors.New("invalid match ID")
	}
	if match.HomeTeamID <= 0 || match.AwayTeamID <= 0 {
		return nil, errors.New("invalid team IDs")
	}
	
	_, err := s.matchRepo.GetByID(match.ID)
	if err != nil {
		return nil, errors.New("match not found")
	}
	
	return s.matchRepo.Update(match)
}

func (s *MatchService) DeleteMatch(id int) error {
	if id <= 0 {
		return errors.New("invalid match ID")
	}
	
	_, err := s.matchRepo.GetByID(id)
	if err != nil {
		return errors.New("match not found")
	}
	
	return s.matchRepo.Delete(id)
}

func (s *MatchService) GetCount() (int64, error) {
	return s.matchRepo.Count()
}