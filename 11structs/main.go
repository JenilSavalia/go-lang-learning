package main

import "fmt"

func main() {

	// there is no inheritance , No super, paent all that stuff in GO lang

	jenil := User{"Jenil", "jenil@go.dev", true, 20}

	fmt.Println(jenil)

}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

// note the upper case of first letter in User or fields like Name , Email etc,
// it means that they are publically accessable
