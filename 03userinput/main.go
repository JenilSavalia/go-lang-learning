package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "enter the input"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rateing :")

	// comma ok syntax || err ok

	input, err := reader.ReadString('\n')
 
	if err != nil {

	}

	fmt.Println("Thanks For Rateing", input)
	fmt.Printf("Type of rateing %T", input)

}
