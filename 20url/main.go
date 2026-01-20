package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https:/gurukul.org/branches?mid=AB9642&branch=hyd"

func main() {

	fmt.Println(myurl)

	parsedUrl, _ := url.Parse(myurl)

	fmt.Println(parsedUrl.Path)
	fmt.Println(parsedUrl.Port())
	fmt.Println(parsedUrl.RawQuery)
	fmt.Println(parsedUrl.Scheme)
	fmt.Println(parsedUrl.Query())

	query_params := parsedUrl.Query()

	for key, val := range query_params {
		fmt.Println(key, " : ", val)
	}

	// generate url

	partsofUrl := &url.URL{
		Scheme:   "https",
		Host:     "gurukul.org",
		Path:     "/branch",
		RawQuery: "mid=AB9642&branch=hyd",
	}

	url2 := partsofUrl.String()

	fmt.Println(url2)

}
