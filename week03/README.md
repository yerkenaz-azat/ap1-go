# Week 3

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