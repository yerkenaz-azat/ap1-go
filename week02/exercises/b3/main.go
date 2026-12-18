package main

import "fmt"

func main() {
	scores := map[string]int{"aigerim": 0, "daniyar": 85}

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		v, ok := scores[name]
		switch {
		case !ok:
			fmt.Println(name, "-> no such student")
		case v == 0:
			fmt.Println(name, "-> score 0 (present)")
		default:
			fmt.Println(name, "-> score ", v)
		}
	}
}
