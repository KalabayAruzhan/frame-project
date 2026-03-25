package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

type CategoryHandler struct {
	Store *Store
}

func NewCategoryHandler(store *Store) *CategoryHandler {
	return &CategoryHandler{Store: store}
}

func (h *CategoryHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	var list []models.Category
	for _, c := range h.Store.Categories {
		list = append(list, c)
	}
	json.NewEncoder(w).Encode(list)
}

func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var c models.Category
	json.NewDecoder(r.Body).Decode(&c)

	c.ID = h.Store.NextCategoryID
	h.Store.NextCategoryID++
	h.Store.Categories[c.ID] = c

	json.NewEncoder(w).Encode(c)
}
