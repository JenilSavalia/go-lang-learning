package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	response, err := http.Get("https://gurukul.org/")

	if err != nil {
		panic(err)
	}

	defer response.Body.Close()
	fmt.Println(response.Body)

	databyte, err := io.ReadAll(response.Body)

	if err != nil {
		panic(err)
	}

	fmt.Println(databyte)

	content := string(databyte)

	fmt.Println(content)

}
