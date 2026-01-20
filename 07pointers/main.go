package main

import "fmt"

func main() {
	var prt *int
	muNumber := 23

	prt = &muNumber
	fmt.Println("Memory adderss", prt)
	fmt.Println("Value of pointer", *prt)
}
