package repository

import "github.com/harsh-patel/slack/internal/domain"

  type UserRepository interface {
      Save(user *domain.User) error
      FindByID(id string) (*domain.User, error)
      FindAll() ([]*domain.User, error)
  }

type InMemoryUserRepository struct {
	users map[string]*domain.User
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: make(map[string]*domain.User),
	}
}


func (r *InMemoryUserRepository) Save(user *domain.User) error {
	r.users[user.ID] = user
	return nil
}

func (r *InMemoryUserRepository) FindByID(id string) (*domain.User, error) {
	user, exists := r.users[id]
	if !exists {
		return nil, nil
	}
	return user, nil
}

func (r *InMemoryUserRepository) FindAll() ([]*domain.User, error) {
	var allUsers []*domain.User
	for _, user := range r.users {
		allUsers = append(allUsers, user)
	}
	return allUsers, nil
}