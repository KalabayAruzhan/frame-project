package handlers

import (
	"bookstore/models"
	"sync"
)

type Store struct {
	Books      map[int]models.Book
	Authors    map[int]models.Author
	Categories map[int]models.Category

	NextBookID     int
	NextAuthorID   int
	NextCategoryID int

	Mu sync.Mutex
}

func NewStore() *Store {
	return &Store{
		Books:          make(map[int]models.Book),
		Authors:        make(map[int]models.Author),
		Categories:     make(map[int]models.Category),
		NextBookID:     1,
		NextAuthorID:   1,
		NextCategoryID: 1,
	}
}
