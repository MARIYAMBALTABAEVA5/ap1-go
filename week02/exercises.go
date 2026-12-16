package main

import (
	"catalogapp/catalog"
	"fmt"
)

type Member struct {
	ID    int
	Name  string
	Email string
}

func runB1() {
	// First member: initialize with field names
	member1 := Member{
		ID:    1,
		Name:  "Aigerim",
		Email: "aigerim@gmail.com",
	}

	// Second member: zero value
	var member2 Member

	// Fill fields one by one
	member2.ID = 2
	member2.Name = "Daniyar"
	member2.Email = "daniyar@gmail.com"

	fmt.Printf("%+v\n", member1)
	fmt.Printf("%+v\n", member2)
}
func runB2() {
	numbers := make([]int, 3, 5)

	numbers[0] = 10
	numbers[1] = 20
	numbers[2] = 30

	fmt.Println("Slice:", numbers)
	fmt.Println("Length:", len(numbers))
	fmt.Println("Capacity:", cap(numbers))

	numbers = append(numbers, 40)

	fmt.Println("After append:", numbers)
	fmt.Println("New length:", len(numbers))
	fmt.Println("New capacity:", cap(numbers))
}
func runB3() {
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	names := []string{"aigerim", "daniyar", "timur"}

	for _, name := range names {
		score, exists := scores[name]

		if !exists {
			fmt.Println(name, ": no such student")
		} else if score == 0 {
			fmt.Println(name, ": score 0 (present)")
		} else {
			fmt.Println(name, ": score", score)
		}
	}
}
func runB4() {
	books := []catalog.Book{
		{ID: 1, Title: "Go Programming", Author: "John", Year: 2022},
		{ID: 2, Title: "Clean Code", Author: "Robert", Year: 2008},
		{ID: 3, Title: "The Go Book", Author: "Alex", Year: 2022},
		{ID: 4, Title: "Learning Go", Author: "Mia", Year: 2023},
	}

	countByYear := make(map[int]int)

	for _, book := range books {
		countByYear[book.Year]++
	}

	fmt.Println("Books by year:")
	for year, count := range countByYear {
		fmt.Println(year, ":", count)
	}

	fmt.Println("Books from 2022:", countByYear[2022])
}

// I1: Fix the bug
type Shelf struct {
	titles []string
}

// Add adds a title to the shelf.
func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

// Len returns the number of titles.
func (s *Shelf) Len() int {
	return len(s.titles)
}

func runI1() {
	sh := Shelf{}

	sh.Add("Go")

	fmt.Println("\nTASK I1: Fix the bug")
	fmt.Println("Number of titles:", sh.Len())
	fmt.Println("Titles:", sh.titles)
}
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, book := range books {
		result[book.Author] = append(result[book.Author], book)
	}

	return result
}
func runI3() {
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)

	fmt.Println("\nTASK I3: Predict sharing")
	fmt.Println("nums:", nums)
	fmt.Println("a:", a)
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

var _ catalog.Finder = emptyFinder{}

func runI4() {
	fmt.Println("\nTASK I4: Your own Finder")
	show(emptyFinder{}, 1)
}

func show(f catalog.Finder, id int) {
	book, err := f.FindByID(id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(book)
}
