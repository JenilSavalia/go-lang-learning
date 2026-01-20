package main

import "fmt"

// this is the main entry point

func main() {

	// result := add(4, 5)
	result, Message := addDymanic(4, 5, 1, 9, 2)
	fmt.Println(result)
	fmt.Println(Message)

	// note : function cannot be declared inside the main function, only can be called

}

// handling dynamic parameters

func addDymanic(values ...int) (int, string) {
	total := 0
	fmt.Println(values)
	for _, val := range values {
		total += val
	}
	return total, "Message from addDynamic Function"
}

func add(val1 int, val2 int) int {
	return val1 + val2
}
