package model

import "errors"

var ErrNotFound = errors.New("malumot topilmadi")


type Book struct {
	ID     int
	Title  string
	Author string
	Price  int
}
