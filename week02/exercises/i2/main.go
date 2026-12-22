package main

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func byAuthor(books []Book) map[string][]Book {
	grouped := make(map[string][]Book)
	for _, b := range books {
		grouped[b.Author] = append(grouped[b.Author], b)
	}
	return grouped
}

func main() {
	books := []Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2023},
	}

	grouped := byAuthor(books)
	for _, b := range grouped["Alex Edwards"] {
		fmt.Println(b.Title)
	}
}
