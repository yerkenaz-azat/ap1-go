# Week 3

We count books published after 2000 in three ways: sequentially, with a worker pool and channels, and with a mutex.

## Step 7.6: three counts
```
erkenaz@MacBook-Air-Erkenaz week03 % go run .
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true
erkenaz@MacBook-Air-Erkenaz week03 % go run -race .
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true
```

## Step 7.7: race detector
```
erkenaz@MacBook-Air-Erkenaz week03 % go run -race . -mode=racy
==================
WARNING: DATA RACE
Read at 0x00c0001ddde8 by goroutine 8:
  main.countRacy.func1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:25 +0xe8
  main.countRacy.gowrap1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:28 +0x50

Previous write at 0x00c0001ddde8 by goroutine 9:
  main.countRacy.func1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:25 +0xf8
  main.countRacy.gowrap1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:28 +0x50

Goroutine 8 (running) created at:
  main.countRacy()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:21 +0x9c
  main.main()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:43 +0x138

Goroutine 9 (finished) created at:
  main.countRacy()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:21 +0x9c
  main.main()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:43 +0x138
==================
==================
WARNING: DATA RACE
Write at 0x00c0001ddde8 by goroutine 10:
  main.countRacy.func1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:25 +0xf8
  main.countRacy.gowrap1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:28 +0x50

Previous write at 0x00c0001ddde8 by goroutine 8:
  main.countRacy.func1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:25 +0xf8
  main.countRacy.gowrap1()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:28 +0x50

Goroutine 10 (running) created at:
  main.countRacy()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:21 +0x9c
  main.main()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:43 +0x138

Goroutine 8 (running) created at:
  main.countRacy()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:21 +0x9c
  main.main()
      /Users/erkenaz/Desktop/ap1-go/week03/main.go:43 +0x138
==================
racy: 252
Found 2 data race(s)
exit status 66
```

## Step 7.8: cancel
```
erkenaz@MacBook-Air-Erkenaz week03 % go run . -mode=cancel
counted before stop: true
error: context canceled
all workers exited: true
```

## Explanation
 
## Explanation

The producer closes `jobs` because it is the only goroutine that sends into it.
No worker can close `results`, since other workers may still be sending, so a coordinator closes it after `wg.Wait()`.
In `CountMutex`, the mutex protects the line `total++`, so only one goroutine can change the counter at a time.
When the context is cancelled, `ctx.Done()` is closed: the producer stops and closes `jobs`, and workers exit through `ctx.Done()` or when their `range jobs` loop ends.