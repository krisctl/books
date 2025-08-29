package util

import "github.com/krisctl/books/internal/pkg/model"

func ToDBBook(book *model.Book) *model.BookDB {
	return &model.BookDB{
		Isbn:      book.Isbn,
		Name:      book.Name,
		Publisher: book.Publisher,
	}
}

func ToBook(dbBook *model.BookDB) *model.Book {
	return &model.Book{
		Isbn:      dbBook.Isbn,
		Name:      dbBook.Name,
		Publisher: dbBook.Publisher,
	}
}
