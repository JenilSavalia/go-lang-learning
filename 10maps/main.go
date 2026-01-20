package main

import "fmt"

func main() {

	language := make(map[string]string)

	language["js"] = "javascript"
	language["ts"] = "typescript"
	language["rb"] = "ruby"

	fmt.Println(language)

	fmt.Println(language["js"])

	delete(language, "rb")

	fmt.Println(language)

	// looping the map

	for key, value := range language {
		fmt.Println(key, " : ", value);
	}

}
