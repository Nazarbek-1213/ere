package model

import "time"

type Loan struct {
	ID           int        `json:"id"`
	BookID       int        `json:"book_id"`
	ReaderID     int        `json:"reader_id"`
	LibrarianID  int        `json:"librarian_id"`
	GivenAt      time.Time  `json:"given_at"`
	DurationDays int        `json:"duration_days"`
	ReturnedAt   *time.Time `json:"returned_at"` 
}

func (l *Loan) Validate() error {
	if l.BookID <= 0 || l.ReaderID <= 0 || l.LibrarianID <= 0 || l.DurationDays <= 0 {
		return ErrInvalid
	}
	return nil
}