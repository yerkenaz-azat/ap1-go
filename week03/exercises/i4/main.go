package main

import (
	"fmt"
	"sync"
)

type Book struct {
	Title string
	Year  int
}

func main() {
	books := []Book{
		{Title: "A", Year: 1998},
		{Title: "B", Year: 2005},
		{Title: "C", Year: 2010},
		{Title: "D", Year: 2005},
		{Title: "E", Year: 1985},
	}

	after := 2000
	workers := 2

	jobs := make(chan Book)
	years := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > after {
					years <- b.Year
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(years)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			jobs <- b
		}
	}()

	counts := make(map[int]int)
	for y := range years {
		counts[y]++
	}

	fmt.Println(counts)
}
