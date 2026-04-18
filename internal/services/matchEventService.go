package services

import (
	"errors"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type MatchEventService struct {
	eventRepo *store.MatchEventRepository
}

func NewMatchEventService(eventRepo *store.MatchEventRepository) *MatchEventService {
	return &MatchEventService{eventRepo: eventRepo}
}

func (s *MatchEventService) GetEventsForMatch(matchID int) ([]models.MatchEvent, error) {
	if matchID <= 0 {
		return nil, errors.New("invalid match ID")
	}
	return s.eventRepo.GetByMatch(matchID)
}

func (s *MatchEventService) AddEvent(matchID, userID int, eventType, content string, minute int) (*models.MatchEvent, error) {
	if matchID <= 0 {
		return nil, errors.New("invalid match ID")
	}
	if userID <= 0 {
		return nil, errors.New("invalid user ID")
	}
	if eventType == "" {
		return nil, errors.New("event type cannot be empty")
	}
	if minute < 0 {
		return nil, errors.New("minute cannot be negative")
	}

	ev := &models.MatchEvent{
		MatchID: matchID,
		UserID:  userID,
		Type:    eventType,
		Content: content,
		Minute:  minute,
	}
	return s.eventRepo.Create(ev)
}

func (s *MatchEventService) UpdateEvent(id int, content string, minute int) (*models.MatchEvent, error) {
	ev, err := s.eventRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	ev.Content = content
	ev.Minute = minute
	return s.eventRepo.Update(ev)
}

func (s *MatchEventService) DeleteEvent(id int) error {
	return s.eventRepo.Delete(id)
}

