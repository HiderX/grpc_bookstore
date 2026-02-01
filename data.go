package main

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func NewDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	db.AutoMigrate(&Shelf{}, &Book{})
	return db, nil
}

type Shelf struct {
	gorm.Model
	Theme string
	Size  int64
}

type Book struct {
	gorm.Model
	Title   string
	Author  string
	ShelfID uint
}

type BookStore struct {
	db *gorm.DB
}

func (s *BookStore) ListShelves() ([]Shelf, error) {
	var shelves []Shelf
	err := s.db.Find(&shelves).Error
	return shelves, err
}

func (s *BookStore) CreateShelf(shelf *Shelf) error {
	return s.db.Create(shelf).Error
}

func (s *BookStore) GetShelf(id uint) (*Shelf, error) {
	var shelf Shelf
	err := s.db.First(&shelf, id).Error
	return &shelf, err
}

func (s *BookStore) DeleteShelf(id uint) error {
	return s.db.Delete(&Shelf{}, id).Error
}

func (s *BookStore) ListBooks(shelfID uint, startID uint, limit int) ([]Book, error) {
	var books []Book
	err := s.db.Where("shelf_id = ? AND id >= ?", shelfID, startID).
		Order("id asc").
		Limit(limit).
		Find(&books).Error
	return books, err
}

func (s *BookStore) CreateBook(book *Book) error {
	return s.db.Create(book).Error
}

func (s *BookStore) GetBook(id uint) (*Book, error) {
	var book Book
	err := s.db.First(&book, id).Error
	return &book, err
}

func (s *BookStore) DeleteBook(id uint) error {
	return s.db.Delete(&Book{}, id).Error
}
