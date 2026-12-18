package main

import (
	"catalogapp/catalog"
	"fmt"
)

func main() {
	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
		{ID: 4, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
	}

	counts := map[int]int{}
	for _, b := range books {
		counts[b.Year]++
	}
	fmt.Println("books from 2022: ", counts[2022])
}
