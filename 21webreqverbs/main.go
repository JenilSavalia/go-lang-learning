package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {

	getRequets()

}

func getRequets() {
	const myurl = "https://gurukul.org"

	res, err := http.Get(myurl)

	if err != nil {
		panic(err)
	}

	defer res.Body.Close()

	var responseString strings.Builder

	byteRes, _ := io.ReadAll(res.Body)
	byteCount, _ := responseString.Write(byteRes)

	fmt.Println(byteCount)
	fmt.Println(responseString.String())

	// fmt.Println(string(byteRes))

}

func postJSONRequest() {

	const myurl = "https://localhost:5000/post"

	// json payload

	reqBody := strings.NewReader(`
		{
			"message" : "Hello from go laongg",
			"author" : "Jenil Savalia" 
		}
	`)

	res, err := http.Post(myurl, "application/json", reqBody)

	if err != nil {
		panic(err)
	}
	defer res.Body.Close()

	byteData, _ := io.ReadAll(res.Body)

	fmt.Println(string(byteData))

}

func postFormDatarequest() {

	const myurl = "https://localhost:5000/postForm"

	data := url.Values{}

	data.Add("firstName", "Jenil")
	data.Add("LastName", "Savalia")
	data.Add("Age", "20")

	res, err := http.PostForm(myurl, data)

	if err != nil {
		panic(err)
	}

	defer res.Body.Close()

	fmt.Println(data.Encode()) // This will print the query string: firstName=Jenil&LastName=Savalia&Age=20

	byteData, _ := io.ReadAll(res.Body)

	fmt.Println(string(byteData))

}
