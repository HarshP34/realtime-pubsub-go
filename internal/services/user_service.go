package services

import (
	"github.com/harsh-patel/slack/internal/domain"
	"github.com/harsh-patel/slack/internal/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(id, username, email string) error {
	user := &domain.User{
		ID:       id,
		Username: username,
		Email:    email,
	}
	return s.repo.Save(user)
}

func (s *UserService) GetUserByID(id string) (*domain.User, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) GetAllUsers() ([]*domain.User, error) {
	return s.repo.FindAll()
}	

