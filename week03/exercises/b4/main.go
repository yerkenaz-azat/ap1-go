package main

import (
	"fmt"
	"sync"
)

func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res[i] = n * n
		}()
	}
	wg.Wait()
	return res
}

func main() {
	fmt.Println(squares([]int{1, 2, 3, 4}))
}
