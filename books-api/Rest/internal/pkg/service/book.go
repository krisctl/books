package service

import (
	"fmt"

	"github.com/krisctl/books/internal/pkg/model"
	"github.com/krisctl/books/internal/pkg/repo"
)

// Service is the place where we make calls to repos and add some
// exception handling
type BookService struct {
	booksRepo *repo.BookRepository
}

func GetNewBookService(booksRepo *repo.BookRepository) BookService {
	return BookService{
		booksRepo: booksRepo,
	}
}

func (bs *BookService) AddBook(book *model.Book) error {
	return bs.booksRepo.AddBook(book)
}

func (bs *BookService) RemoveBook(isbn int) error {
	return bs.booksRepo.RemoveBook(isbn)
}

func (bs *BookService) GetBook(isbn int) (*model.Book, error) {
	book := bs.booksRepo.GetBook(isbn)
	if book != nil {
		return book, nil
	}
	return nil, fmt.Errorf("no books with isbn: %d", isbn)
}

func (bs *BookService) GetAllBooks() ([]*model.Book, error) {
	books, err := bs.booksRepo.GetAllBooks()
	if err != nil {
		return nil, err
	}
	if len(books) == 0 {
		return nil, fmt.Errorf("no books present")
	}
	return books, nil
}

func (bs *BookService) UpdateBook(book *model.Book) error {
	return bs.booksRepo.UpdateBook(book)
}
