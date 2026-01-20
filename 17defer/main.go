package main

import "fmt"

// "defer" keyword in front of a function , movets it to left the end of the block (i,e after the return statemant)

// when multiple defer are in code, it follows LIFO (last defer is executed first)

func main() {

	defer fmt.Println("Hello")
	fmt.Println("World")

	myDefer()

}

func myDefer() {
	for i := 1; i < 5; i++ {
		defer fmt.Println(i)
	}
}

