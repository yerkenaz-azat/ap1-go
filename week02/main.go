package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{ID: id, Title: "Test Book", Author: "Nobody", Year: 2000}, nil
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("books in catalog:", c.Len())
	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}

	show(c, 2)
	show(c, 42)

	_, err := c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)

	if err := c.Rename(2, "Let's Go Further"); err != nil {
		fmt.Println("error:", err)
	}
	show(c, 2)

	err = c.Rename(42, "X")
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	fmt.Println(c.Search("LET"))
	fmt.Println(len(c.Search("go")))
	fmt.Println(len(c.Search("python")))

	fmt.Println(c.Add(catalog.Book{ID: 3, Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017}))
	fmt.Println(c.Remove(2))
	show(c, 3)
	show(c, 2)
	fmt.Println(c.Len())
	fmt.Println(c.Remove(42))

	s := SliceCatalog{books: c.All()}
	show(s, 3)
	show(s, 42)
}

type SliceCatalog struct{ books []catalog.Book }

func (s SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}
