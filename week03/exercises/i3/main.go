package main

import (
	"fmt"
	"sync"
)

func main() {
	books := []string{"Go", "Linux", "SQL", "Networks"}

	var titles []string
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, title := range books {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()

			mu.Lock()
			titles = append(titles, t)
			mu.Unlock()
		}(title)
	}

	wg.Wait()
	fmt.Println(titles)
}
