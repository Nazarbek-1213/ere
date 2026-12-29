package memory

import (
	"ddd/model"
	"slices"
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

func (r *BookRepo) GetById(id int) (model.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, i := range r.books {
		if i.ID == id {
			return i, nil
		}
	}
	return model.Book{}, model.ErrNotFound
}

func (r *BookRepo) Deletebyid(id int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for idx, i := range r.books {
		if i.ID == id {
			r.books = slices.Delete(r.books, idx, idx+1)
			return true, nil
		}
	}
	return false, model.ErrNotFound
}

func (r *BookRepo) Update(id int, b model.Book) (model.Book,error){
	r.mu.Lock()
	defer r.mu.Unlock()
	for idx,i :=range r.books{
		if i.ID==id{
			r.books[idx].Title=b.Title
			r.books[idx].Author=b.Author
			r.books[idx].Price=b.Price
			return r.books[idx],nil
		}
	}
	return model.Book{},model.ErrNotFound
}
