package services

import (
	"errors"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type NewsService struct {
	newsRepo *store.NewsRepository
}

func NewNewsService(newsRepo *store.NewsRepository) *NewsService {
	return &NewsService{newsRepo: newsRepo}
}

func (s *NewsService) GetAllNews() ([]models.News, error) {
	return s.newsRepo.GetAll()
}

func (s *NewsService) GetNewsByID(id int) (*models.News, error) {
	if id <= 0 {
		return nil, errors.New("invalid news ID")
	}
	return s.newsRepo.GetByID(id)
}

func (s *NewsService) CreateNews(authorID int, title, content, imageURL string) (*models.News, error) {
	if authorID <= 0 {
		return nil, errors.New("invalid author ID")
	}
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}
	if content == "" {
		return nil, errors.New("content cannot be empty")
	}

	item := &models.News{
		AuthorID: authorID,
		Title:    title,
		Content:  content,
		ImageURL: imageURL,
	}
	return s.newsRepo.Create(item)
}

func (s *NewsService) UpdateNews(id int, title, content, imageURL string) (*models.News, error) {
	if id <= 0 {
		return nil, errors.New("invalid news ID")
	}
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}
	if content == "" {
		return nil, errors.New("content cannot be empty")
	}

	item, err := s.newsRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	item.Title = title
	item.Content = content
	item.ImageURL = imageURL
	return s.newsRepo.Update(item)
}

func (s *NewsService) DeleteNews(id int) error {
	if id <= 0 {
		return errors.New("invalid news ID")
	}
	return s.newsRepo.Delete(id)
}

func (s *NewsService) GetCount() (int64, error) {
	return s.newsRepo.Count()
}

