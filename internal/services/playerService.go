package services

import (
	"errors"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type PlayerService struct {
	playerRepo *store.PlayerRepository
}

func NewPlayerService(playerRepo *store.PlayerRepository) *PlayerService {
	return &PlayerService{playerRepo: playerRepo}
}

func (s *PlayerService) GetAllPlayers() ([]models.Player, error) {
	return s.playerRepo.GetAll()
}

func (s *PlayerService) GetPlayerByID(id int) (*models.Player, error) {
	if id <= 0 {
		return nil, errors.New("invalid player ID")
	}
	return s.playerRepo.GetByID(id)
}

func (s *PlayerService) GetPlayersByTeam(teamID int) ([]models.Player, error) {
	if teamID <= 0 {
		return nil, errors.New("invalid team ID")
	}
	return s.playerRepo.GetByTeam(teamID)
}

func (s *PlayerService) CreatePlayer(player *models.Player) (*models.Player, error) {
	if player.Name == "" {
		return nil, errors.New("player name cannot be empty")
	}
	if player.TeamID <= 0 {
		return nil, errors.New("invalid team ID")
	}
	
	return s.playerRepo.Create(player)
}

func (s *PlayerService) UpdatePlayer(player *models.Player) (*models.Player, error) {
	if player.ID <= 0 {
		return nil, errors.New("invalid player ID")
	}
	if player.Name == "" {
		return nil, errors.New("player name cannot be empty")
	}
	
	_, err := s.playerRepo.GetByID(player.ID)
	if err != nil {
		return nil, errors.New("player not found")
	}
	
	return s.playerRepo.Update(player)
}

func (s *PlayerService) DeletePlayer(id int) error {
	if id <= 0 {
		return errors.New("invalid player ID")
	}
	
	_, err := s.playerRepo.GetByID(id)
	if err != nil {
		return errors.New("player not found")
	}
	
	return s.playerRepo.Delete(id)
}

func (s *PlayerService) GetCount() (int64, error) {
	return s.playerRepo.Count()
}