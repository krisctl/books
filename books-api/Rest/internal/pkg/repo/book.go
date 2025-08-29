package repo

import (
	"github.com/krisctl/books/internal/pkg/model"
	"github.com/krisctl/books/internal/util"
	"gorm.io/gorm"
)

// Read, update, create, delete book
type BookRepository struct {
	db *gorm.DB
}

func GetNewBookRepository(gormDB *gorm.DB) *BookRepository {
	return &BookRepository{db: gormDB}
}

// Should we pass BookDB or Book model to this function?
func (br BookRepository) AddBook(book *model.Book) error {
	// Convert the model book into a bookDb and save to database
	bookDB := util.ToDBBook(book)
	br.db.Create(bookDB)
	return nil
}

func (br BookRepository) UpdateBook(book *model.Book) error {
	bookDB := util.ToDBBook(book)
	tx := br.db.Model(&bookDB).Where("isbn = ?", book.Isbn).Update("name", "publisher")
	return tx.Error
}

func (br BookRepository) GetBook(isbn int) *model.Book {
	var bookDB *model.BookDB
	br.db.First(bookDB, isbn)
	return util.ToBook(bookDB)
}

func (br BookRepository) GetAllBooks() ([]*model.Book, error) {
	booksDB := make([]*model.BookDB, 0)
	res := br.db.Find(booksDB)
	if res.Error != nil {
		return nil, res.Error
	}
	books := make([]*model.Book, 0)
	for _, book := range booksDB {
		books = append(books, util.ToBook(book))
	}
	return books, nil
}

func (br BookRepository) RemoveBook(isbn int) error {
	br.db.Delete(&model.BookDB{}, isbn)
	return nil
}
