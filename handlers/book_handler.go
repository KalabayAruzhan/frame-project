package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

type BookHandler struct {
	Store *Store
}

func NewBookHandler(store *Store) *BookHandler {
	return &BookHandler{Store: store}
}

func (h *BookHandler) GetBooks(w http.ResponseWriter, r *http.Request) {
	var books []models.Book
	for _, b := range h.Store.Books {
		books = append(books, b)
	}
	json.NewEncoder(w).Encode(books)
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var b models.Book
	json.NewDecoder(r.Body).Decode(&b)

	b.ID = h.Store.NextBookID
	h.Store.NextBookID++
	h.Store.Books[b.ID] = b

	json.NewEncoder(w).Encode(b)
}

func (h *BookHandler) GetBookByID(w http.ResponseWriter, r *http.Request, id int) {
	b := h.Store.Books[id]
	json.NewEncoder(w).Encode(b)
}

func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request, id int) {
	var b models.Book
	json.NewDecoder(r.Body).Decode(&b)

	b.ID = id
	h.Store.Books[id] = b

	json.NewEncoder(w).Encode(b)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request, id int) {
	delete(h.Store.Books, id)
	json.NewEncoder(w).Encode(map[string]string{"message": "deleted"})
}
