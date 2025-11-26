package user

import (
	"api-profile/internal/models"
)

type Service interface {
	Create(user *models.User) error
	List() ([]models.User, error)
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) Create(user *models.User) error {
	return s.repo.Create(user)
}

func (s *service) List() ([]models.User, error) {
	return s.repo.FindAll()
}
