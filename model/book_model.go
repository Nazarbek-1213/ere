package model

import "time"

type Book struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Count     int       `json:"count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (b *Book) Validate() error {
	if b.Title == "" || b.Author == "" || b.Count < 0 {
		return ErrInvalid
	}
	return nil
}