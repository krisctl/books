package model

import "gorm.io/gorm"

// What does this interface have?
type Tabler interface {
	TableName() string
}

type BookDB struct {
	gorm.Model
	Isbn      int    `json:"isbn"`
	Name      string `json:"name"`
	Publisher string `json:"publisher"`
}

// This struct is implementing Tabler interface. But why?
func (BookDB) TableName() string {
	return "books"
}
