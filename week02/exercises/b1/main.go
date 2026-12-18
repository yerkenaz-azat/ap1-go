package main

import "fmt"

type Member struct {
	ID          int
	Name, Email string
}

func main() {
	m1 := Member{ID: 1, Name: "Yerkenaz", Email: "yerkenaz@gmail.com"}

	var m2 Member
	m2.ID = 2
	m2.Name = "Perizat"
	m2.Email = "perizat@gmail.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)
}
