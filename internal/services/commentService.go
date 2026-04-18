package services

import (
	"errors"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type CommentService struct {
	commentRepo *store.CommentRepository
}

func NewCommentService(commentRepo *store.CommentRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo}
}

func (s *CommentService) GetCommentsForMatch(matchID int) ([]models.Comment, error) {
	if matchID <= 0 {
		return nil, errors.New("invalid match ID")
	}
	return s.commentRepo.GetByMatch(matchID)
}

func (s *CommentService) AddComment(matchID int, userID int, content string) (*models.Comment, error) {
	if matchID <= 0 {
		return nil, errors.New("invalid match ID")
	}
	if userID <= 0 {
		return nil, errors.New("invalid user ID")
	}
	if len(content) == 0 {
		return nil, errors.New("comment content cannot be empty")
	}

	comment := &models.Comment{
		MatchID: matchID,
		UserID:  userID,
		Content: content,
	}
	return s.commentRepo.Create(comment)
}

func (s *CommentService) DeleteComment(id int) error {
	if id <= 0 {
		return errors.New("invalid comment ID")
	}
	return s.commentRepo.Delete(id)
}

func (s *CommentService) GetCommentsForNews(newsID int) ([]models.Comment, error) {
	if newsID <= 0 {
		return nil, errors.New("invalid news ID")
	}
	return s.commentRepo.GetByNews(newsID)
}

func (s *CommentService) AddNewsComment(newsID int, userID int, content string) (*models.Comment, error) {
	if newsID <= 0 {
		return nil, errors.New("invalid news ID")
	}
	if userID <= 0 {
		return nil, errors.New("invalid user ID")
	}
	if len(content) == 0 {
		return nil, errors.New("comment content cannot be empty")
	}

	comment := &models.Comment{
		NewsID:  newsID,
		UserID:  userID,
		Content: content,
	}
	return s.commentRepo.Create(comment)
}

func (s *CommentService) GetCommentByID(id int) (*models.Comment, error) {
	if id <= 0 {
		return nil, errors.New("invalid comment ID")
	}
	return s.commentRepo.GetByID(id)
}

func (s *CommentService) UpdateComment(id int, content string) (*models.Comment, error) {
	if id <= 0 {
		return nil, errors.New("invalid comment ID")
	}
	if len(content) == 0 {
		return nil, errors.New("comment content cannot be empty")
	}

	comment, err := s.commentRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	comment.Content = content
	return s.commentRepo.Update(comment)
}


