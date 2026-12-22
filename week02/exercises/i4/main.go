package main

import (
	"catalogapp/catalog"
	"fmt"
)

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

func main() {
	show(emptyFinder{}, 7)
}
