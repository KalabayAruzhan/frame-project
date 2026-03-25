package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

type AuthorHandler struct {
	Store *Store
}

func NewAuthorHandler(store *Store) *AuthorHandler {
	return &AuthorHandler{Store: store}
}

func (h *AuthorHandler) GetAuthors(w http.ResponseWriter, r *http.Request) {
	var authors []models.Author
	for _, a := range h.Store.Authors {
		authors = append(authors, a)
	}
	json.NewEncoder(w).Encode(authors)
}

func (h *AuthorHandler) CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var a models.Author
	json.NewDecoder(r.Body).Decode(&a)

	a.ID = h.Store.NextAuthorID
	h.Store.NextAuthorID++
	h.Store.Authors[a.ID] = a

	json.NewEncoder(w).Encode(a)
}
