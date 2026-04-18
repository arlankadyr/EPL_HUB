package services

import (
	"errors"
	"strings"

	"assignment3/internal/models"
	"assignment3/internal/store"
)

type UserService struct {
	userRepo *store.UserRepository
}

func NewUserService(userRepo *store.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	return s.userRepo.GetAll()
}

func (s *UserService) GetUserByID(id int) (*models.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user ID")
	}
	return s.userRepo.GetByID(id)
}

func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}
	return s.userRepo.GetByEmail(email)
}

func (s *UserService) CreateUser(user *models.User) (*models.User, error) {
	user.Email = strings.TrimSpace(strings.ToLower(user.Email))
	if user.Email == "" {
		return nil, errors.New("email cannot be empty")
	}
	if user.Role == "" {
		user.Role = models.RoleUser
	}
	return s.userRepo.Create(user)
}

func (s *UserService) UpdateUser(user *models.User) (*models.User, error) {
	if user.ID <= 0 {
		return nil, errors.New("invalid user ID")
	}
	user.Email = strings.TrimSpace(strings.ToLower(user.Email))
	if user.Email == "" {
		return nil, errors.New("email cannot be empty")
	}
	return s.userRepo.Update(user)
}

func (s *UserService) DeleteUser(id int) error {
	if id <= 0 {
		return errors.New("invalid user ID")
	}
	return s.userRepo.Delete(id)
}

func (s *UserService) GetCount() (int64, error) {
	return s.userRepo.Count()
}

func (s *UserService) GetCountByRole(role string) (int64, error) {
	return s.userRepo.CountByRole(role)
}

