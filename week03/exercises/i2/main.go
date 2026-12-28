package main

import (
	"errors"
	"fmt"
	"time"
)

func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case msg := <-ch:
		return msg, nil
	case <-time.After(d):
		return "", errors.New("timeout")
	}
}

func main() {
	ch := make(chan string)

	go func() {
		time.Sleep(30 * time.Millisecond)
		ch <- "done"
	}()

	res, err := firstOrTimeout(ch, 100*time.Millisecond)
	fmt.Println(res, err)
}
