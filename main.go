package main

import (
	"bookstore/handlers"
	"bookstore/models"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func main() {
	store := handlers.NewStore()

	authorHandler := handlers.NewAuthorHandler(store)
	categoryHandler := handlers.NewCategoryHandler(store)
	bookHandler := handlers.NewBookHandler(store)

	seedData(store)

	http.HandleFunc("/authors", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			authorHandler.GetAuthors(w, r)
		case http.MethodPost:
			authorHandler.CreateAuthor(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			categoryHandler.GetCategories(w, r)
		case http.MethodPost:
			categoryHandler.CreateCategory(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			bookHandler.GetBooks(w, r)
		case http.MethodPost:
			bookHandler.CreateBook(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/books/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/books/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			bookHandler.GetBookByID(w, r, id)
		case http.MethodPut:
			bookHandler.UpdateBook(w, r, id)
		case http.MethodDelete:
			bookHandler.DeleteBook(w, r, id)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func seedData(store *handlers.Store) {
	store.Authors[1] = models.Author{ID: 1, Name: "George Orwell"}
	store.Categories[1] = models.Category{ID: 1, Name: "Fiction"}
	store.Books[1] = models.Book{ID: 1, Title: "1984", AuthorID: 1, CategoryID: 1, Price: 10.0}
}
