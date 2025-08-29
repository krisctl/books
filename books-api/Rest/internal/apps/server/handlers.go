package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/krisctl/books/internal/pkg/model"
	"github.com/krisctl/books/internal/pkg/service"
)

type BookHandler struct {
	bookService service.BookService
}

func GetNewBookHandler(bookService service.BookService) *BookHandler {
	return &BookHandler{
		bookService: bookService,
	}
}

func (bh *BookHandler) GetOrRemoveBookHandler(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	isbn, _ := strconv.Atoi(params["isbn"])

	// Query on request method to figure out which API to call
	if r.Method == "GET" {
		// params := r.URL.Query()
		book, err := bh.bookService.GetBook(isbn)
		if err != nil {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithJSON(w, http.StatusOK, book)
	} else if r.Method == "DELETE" {
		err := bh.bookService.RemoveBook(isbn)
		if err != nil {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithJSON(w, http.StatusOK, map[string]string{"message": "book removed"})
		}
	}
}

func (bh *BookHandler) UpsertBookHandler(w http.ResponseWriter, r *http.Request) {
	// One branch for insert, other for update
	var book *model.Book
	decoder := json.NewDecoder(r.Body)
	decoder.Decode(&book)
	if r.Method == "POST" {
		// Insert a new book into the database, book has to come from the payload
		bh.bookService.AddBook(book)
	} else if r.Method == "PUT" {
		// Update the book
		bh.bookService.UpdateBook(book)
	} else {
		respondWithError(w, http.StatusMethodNotAllowed, "invalid request method")
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "book upserted"})
}

func (bh *BookHandler) GetBooksList(w http.ResponseWriter, r *http.Request) {
	books, err := bh.bookService.GetAllBooks()
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
	}
	respondWithJSON(w, http.StatusOK, books)
}

func respondWithError(w http.ResponseWriter, status int, err string) {
	w.Write([]byte(err))
}

func respondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	// How is json able to marshal the content of this interface? - Through reflection
	json, _ := json.Marshal((payload))
	w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(status)
	w.Write(json)
}
