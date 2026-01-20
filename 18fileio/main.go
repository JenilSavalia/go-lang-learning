package main

import (
	"fmt"
	"io"
	"os"
)

func main() {

	file, err := os.Create("./data.txt")

	if err != nil {
		panic(err)
	}
	content := "Hello from goo lang"
	length, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	} else {
		fmt.Printf("length of file is : %v\n", length)
		defer file.Close()
	}
	readFile()
}

func readFile() {
	dataByte, err := os.ReadFile("./data.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("Bytes \n", dataByte)
	fmt.Println("String \n", string(dataByte))

}
