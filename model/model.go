package model

import "errors"

var ErrNotFound=errors.New("malumot topilmadi")

type Book struct {
	ID int
	title string
	author string
	price int
}