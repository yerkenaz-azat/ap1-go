package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

func countRacy(books []batch.Book, after, workers int) int {
	total := 0
	var wg sync.WaitGroup
	size := (len(books) + workers - 1) / workers
	for start := 0; start < len(books); start += size {
		end := min(start+size, len(books))
		wg.Add(1)
		go func(part []batch.Book) {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					total++
				}
			}
		}(books[start:end])
	}
	wg.Wait()
	return total
}

func main() {
	mode := flag.String("mode", "all", "all | racy | cancel | a1 | a2 | a3 | a4")
	flag.Parse()

	books := batch.Generate(1000)
	const after = 2000

	switch *mode {
	case "racy":
		fmt.Println("racy:", countRacy(books, after, 4))

	case "cancel":
		before := runtime.NumGoroutine()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		n, err := batch.CountChannels(ctx, books, after, 4)
		time.Sleep(10 * time.Millisecond)
		fmt.Println("counted before stop:", n <= 325)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	case "a1":
		res, err := batch.CountChannelsTwo(context.Background(), books, 2000, 1970, 4)
		fmt.Println("after 2000:", res.After, "before 1970:", res.Before, "err:", err)

	case "a2":
		before := runtime.NumGoroutine()
		ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
		defer cancel()

		n, err := batch.CountChannelsSlow(ctx, books, after, 4, time.Millisecond)
		time.Sleep(20 * time.Millisecond)
		fmt.Println("partial count:", n)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)

	case "a3":
		bigBooks := batch.Generate(1_000_000)

		t0 := time.Now()
		seq := batch.CountSequential(bigBooks, after)
		seqTime := time.Since(t0)

		t1 := time.Now()
		ch, err := batch.CountChannels(context.Background(), bigBooks, after, 4)
		chTime := time.Since(t1)

		t2 := time.Now()
		mu := batch.CountMutex(bigBooks, after, 4)
		muTime := time.Since(t2)

		fmt.Println("sequential:", seq, seqTime)
		fmt.Println("channels:  ", ch, err, chTime)
		fmt.Println("mutex:     ", mu, muTime)

	case "a4":
		seq := batch.CountSequential(books, after)
		got, err := batch.CountChannelsBatch(context.Background(), books, after, 4)
		fmt.Println("sequential:", seq)
		fmt.Println("fewer msgs:", got, err)
		fmt.Println("equal:     ", seq == got)

	default:
		seq := batch.CountSequential(books, after)
		ch, err := batch.CountChannels(context.Background(), books, after, 4)
		mu := batch.CountMutex(books, after, 4)
		fmt.Println("sequential:", seq)
		fmt.Println("channels:  ", ch, err)
		fmt.Println("mutex:     ", mu)
		fmt.Println("all equal: ", seq == ch && ch == mu)
	}
}
