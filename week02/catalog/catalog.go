// Package catalog keeps books in order and finds them by ID.
package catalog

import (
	"errors"
	"fmt"
	"strings"
)

// Book is one record in the catalog.
type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

// String makes fmt.Println print a book nicely.
func (b Book) String() string {
	return fmt.Sprintf("#%d %s — %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

// Errors the caller can check with errors.Is.
var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

// Catalog stores books in a slice and an index map.
type Catalog struct {
	books []Book
	byID  map[int]int
}

// New returns an empty catalog.
func New() *Catalog {
	return &Catalog{
		byID: make(map[int]int),
	}
}

// Add puts a book at the end.
func (c *Catalog) Add(b Book) error {
	if _, exists := c.byID[b.ID]; exists {
		return ErrDuplicateID
	}

	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1

	return nil
}

// FindByID returns a book by its ID.
func (c *Catalog) FindByID(id int) (Book, error) {
	i, ok := c.byID[id]
	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}

	return c.books[i], nil
}

// Len returns the number of books.
func (c *Catalog) Len() int {
	return len(c.books)
}

// All returns a copy of all books.
func (c *Catalog) All() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)
	return out
}

func (c *Catalog) Rename(id int, title string) error {
	pos, exists := c.byID[id]

	if !exists {
		return fmt.Errorf("rename %d: %w", id, ErrNotFound)
	}

	c.books[pos].Title = title
	return nil
}

// Search returns books whose titles contain q, ignoring letter case.
func (c *Catalog) Search(q string) []Book {
	var result []Book

	q = strings.ToLower(q)

	for _, book := range c.books {
		if strings.Contains(strings.ToLower(book.Title), q) {
			result = append(result, book)
		}
	}

	return result
}

// Remove deletes a book by ID.
func (c *Catalog) Remove(id int) error {
	pos, exists := c.byID[id]

	if !exists {
		return fmt.Errorf("remove %d: %w", id, ErrNotFound)
	}

	c.books = append(c.books[:pos], c.books[pos+1:]...)

	delete(c.byID, id)

	for i := pos; i < len(c.books); i++ {
		c.byID[c.books[i].ID] = i
	}

	return nil
}

// Finder can look up a book by ID.
type Finder interface {
	FindByID(id int) (Book, error)
}

// Compile-time check.
var _ Finder = (*Catalog)(nil)

// SliceCatalog stores books using only a slice.
type SliceCatalog struct {
	books []Book
}

func NewSliceCatalog(books []Book) *SliceCatalog {
	return &SliceCatalog{books: books}
}

// FindByID searches for a book using a loop.
func (s *SliceCatalog) FindByID(id int) (Book, error) {
	for _, book := range s.books {
		if book.ID == id {
			return book, nil
		}
	}

	return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
}

// Compile-time check.
var _ Finder = (*SliceCatalog)(nil)
