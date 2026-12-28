package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

type Counts struct {
	After  int
	Before int
}

func Generate(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{ID: i + 1, Title: fmt.Sprintf("Book %d", i+1), Year: 1950 + i%76}
	}
	return books
}

func CountSequential(books []Book, after int) int {
	n := 0
	for _, b := range books {
		if b.Year > after {
			n++
		}
	}
	return n
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	jobs := make(chan Book)
	results := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for b := range jobs {
				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for r := range results {
		total += r
	}
	return total, ctx.Err()
}

func CountMutex(books []Book, after, workers int) int {
	var (
		mu    sync.Mutex
		total int
		wg    sync.WaitGroup
	)

	size := (len(books) + workers - 1) / workers

	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)
		go func(part []Book) {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}(books[start:end])
	}

	wg.Wait()
	return total
}

// A1
func CountChannelsTwo(ctx context.Context, books []Book, after, before, workers int) (Counts, error) {
	jobs := make(chan Book)
	results := make(chan Counts)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for b := range jobs {
				var c Counts
				if b.Year > after {
					c.After = 1
				}
				if b.Year < before {
					c.Before = 1
				}
				if c.After > 0 || c.Before > 0 {
					select {
					case results <- c:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	var total Counts
	for r := range results {
		total.After += r.After
		total.Before += r.Before
	}
	return total, ctx.Err()
}

// A2
func CountChannelsSlow(ctx context.Context, books []Book, after, workers int, delay time.Duration) (int, error) {
	jobs := make(chan Book)
	results := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for b := range jobs {
				select {
				case <-time.After(delay):
				case <-ctx.Done():
					return
				}

				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for r := range results {
		total += r
	}
	return total, ctx.Err()
}

// A4
func CountChannelsBatch(ctx context.Context, books []Book, after, workers int) (int, error) {
	jobs := make(chan Book)
	results := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			local := 0
			for b := range jobs {
				if b.Year > after {
					local++
				}
			}
			if local > 0 {
				select {
				case results <- local:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for r := range results {
		total += r
	}
	return total, ctx.Err()
}
