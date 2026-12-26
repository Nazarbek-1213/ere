package memory

import (
	"ddd/model"
	"sync"
)

type BookRepo struct {
	mu     sync.RWMutex
	books  []model.Book
	nextID int
}

func NewBookRepo() *BookRepo {
	return &BookRepo{nextID: 1}
}

func (r *BookRepo) Create(b model.Book) model.Book {
	r.mu.Lock()
	defer r.mu.Unlock()

	b.ID = r.nextID
	r.nextID++
	r.books = append(r.books, b)
	return b
}
