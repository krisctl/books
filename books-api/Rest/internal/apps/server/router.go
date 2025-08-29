package server

import (
	"github.com/gorilla/mux"
	"github.com/krisctl/books/internal/pkg/service"
)

func ProvideRouter(bs service.BookService) *mux.Router {
	r := mux.NewRouter()
	booksHandler := GetNewBookHandler(bs)

	r.HandleFunc("/books", booksHandler.GetBooksList).Methods("GET")
	r.HandleFunc("/books/{isbn:[0-9]+}", booksHandler.GetOrRemoveBookHandler).Methods("GET", "DELETE")
	r.HandleFunc("books", booksHandler.UpsertBookHandler).Methods("POST", "PUT")
	return r
}
