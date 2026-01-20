package main

import "fmt"

func main() {

	loginCount := 10

	var result string

	if loginCount < 10 {
		result = "less then 10"
	} else if loginCount > 10 {
		result = "more then 10"
	} else {
		result = "equal to 10"
	}

	fmt.Println(result)

	if 9%2 == 0 {
		fmt.Println("even Number")
	} else {
		fmt.Println("odd number ")
	}


	if num := 2; num < 2{
		fmt.Println("more then 2")
	}else{
		fmt.Println("not less then 2")
	}

}
