package repository

import (
	"ddd/model"
)

type Repository interface {
	Create(b model.Book) model.Book
}

type Service struct {
	repo Repository
}

func NewServise(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(b model.Book) model.Book {
	return s.repo.Create(b)
}
