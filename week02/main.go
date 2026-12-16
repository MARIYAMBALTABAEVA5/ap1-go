package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "Go Programming", Author: "John", Year: 2024},
		{ID: 2, Title: "Clean Code", Author: "Robert Martin", Year: 2008},
		{ID: 3, Title: "The Go Book", Author: "Alex", Year: 2023},
	}

	for _, book := range books {
		if err := c.Add(book); err != nil {
			fmt.Println("Error:", err)
		}
	}

	fmt.Println("All books:")
	for _, book := range c.All() {
		fmt.Println(book)
	}

	fmt.Println("\nTotal books:", c.Len())
	fmt.Println("\nTrying to add duplicate book:")

	err := c.Add(catalog.Book{
		ID:     1,
		Title:  "Another Book",
		Author: "Unknown",
		Year:   2025,
	})

	if errors.Is(err, catalog.ErrDuplicateID) {
		fmt.Println("Duplicate ID detected!")
	}
	fmt.Println("\nTASK A1: Rename")

	err = c.Rename(2, "Effective Go")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		book, _ := c.FindByID(2)
		fmt.Println("Renamed:", book)
	}

	err = c.Rename(99, "Unknown Book")
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("Cannot rename: book not found")
	}

	fmt.Println("\nSearching for book ID 2:")
	book, err := c.FindByID(2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(book)
	}

	fmt.Println("\nSearching for book ID 99:")
	_, err = c.FindByID(99)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("Book not found!")
	}
	fmt.Println("\nTASK A2: Search")

	results := c.Search("go")

	for _, book := range results {
		fmt.Println(book)
	}
	fmt.Println("\nTASK A3: Remove")

	testCatalog := catalog.New()

	testCatalog.Add(catalog.Book{ID: 1, Title: "Book One"})
	testCatalog.Add(catalog.Book{ID: 2, Title: "Book Two"})
	testCatalog.Add(catalog.Book{ID: 3, Title: "Book Three"})

	fmt.Println("Before removal:", testCatalog.All())

	err = testCatalog.Remove(2)
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("After removal:", testCatalog.All())

	book, err = testCatalog.FindByID(3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Found third book:", book)
	}
	fmt.Println("\nTASK B1: Struct")
	runB1()
	fmt.Println("\nTASK B2: Slice")
	runB2()
	fmt.Println("\nTASK B3: Map")
	runB3()
	fmt.Println("\nTASK B4: Count by year")
	runB4()
	runI1()
	fmt.Println("\nTASK I2: Group by author")

	grouped := byAuthor(books)

	for author, authorBooks := range grouped {
		fmt.Println("Author:", author)

		for _, book := range authorBooks {
			fmt.Println("-", book.Title)
		}
	}
	runI3()
	runI4()
	fmt.Println("\nTASK A4: SliceCatalog")

	sliceCatalog := catalog.NewSliceCatalog(books)
	show(sliceCatalog, 2)
}
