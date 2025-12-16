package service

import "fmt"

// Service - слой бизнес-логики
type Service struct {
	repo UserRepo
}

// New - конструктор сервиса
func New(repo UserRepo) *Service {
	return &Service{repo: repo}
}

// FindIDByEmail - возвращает ID пользователя по email
func (s *Service) FindIDByEmail(email string) (int64, error) {
	if email == "" {
		return 0, fmt.Errorf("email is empty")
	}

	user, err := s.repo.ByEmail(email)
	if err != nil {
		return 0, err
	}

	return user.ID, nil
}
