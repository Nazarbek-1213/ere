package repository

import (
	"ddd/model"
)

type Repository interface {
	Create(b model.Book) model.Book
	GetById(id int) (model.Book, error)
	Deletebyid(id int) (bool, error)
	Update(id int, b model.Book) (model.Book, error)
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

func (s *Service) GetById(id int) (model.Book, error) {
	return s.repo.GetById(id)
}

func (s *Service) Deletebyid(id int) (bool, error) {
	return s.repo.Deletebyid(id)
}

func (s *Service) Update(id int, b model.Book) (model.Book, error) {
	return s.repo.Update(id, b)
}
