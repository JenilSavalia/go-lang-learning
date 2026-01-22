package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	//  ___     _____   // this will be reflected as key name when json is encoded (json.Marshal)
	Name     string   `json:"coursename"`
	Price    int      `json:"courseprice"`
	Platform string   `json:"website"`
	password string   `json:"-"`
	Tags     []string `json:"tags,omitempty"`
}

// json encoding : converting data (slices,array..) into valid json

func main() {

	decodeJson()

}

func encodeJson() {
	myCourses := []course{
		{"100x Devs 1", 5599, "100xdevs.com", "devs123", []string{"web-dev", "dev-ops"}},
		{"100x Devs 2", 5599, "100xdevs.com", "devs456", nil},
		{"100x Devs 3", 5599, "100xdevs.com", "devs759", []string{"ai-ml", "mlops"}},
	}

	fmt.Printf("%T", myCourses)

	// encode this data to json

	// finalJson, err := json.Marshal(myCourses)

	// MarshalIndent ads tabs and spcaes (formats the output json)
	finalJson, err := json.MarshalIndent(myCourses, "", "\t")

	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finalJson)

}

func decodeJson() {

	jsonFromWeb := []byte(`
	{
		"coursename": "100x Devs 3",
		"courseprice": 5599,
		"website": "100xdevs.com",
		"tags": ["ai-ml", "mlops"]
	}
	`)

	// we would store our decoded json in this var of type course (which is struct)
	var courseJson course

	var mapCourseJson map[string]interface{} // interface is used value is dynamic (it can be array,slice,string)

	isValid := json.Valid(jsonFromWeb)

	if isValid {
		fmt.Println("Json is valid")
		json.Unmarshal(jsonFromWeb, &courseJson)    // passing referenct of var where i want to store decoded json
		json.Unmarshal(jsonFromWeb, &mapCourseJson) // passing referenct of var where i want to store decoded json
		fmt.Printf("%#v\n", courseJson)

		// when decoding the json , alias "json:courcsname" -> Course is converted  back to struct structure
		// main.course{Name:"100x Devs 3", Price:5599, Platform:"100xdevs.com", password:"", Tags:[]string{"ai-ml", "mlops"}}


		// some case where you want to add data or modify data in json , we store json values in map

		mapCourseJson["coursename"] = "jeinl"
		for k, v := range mapCourseJson {
			fmt.Println(k, " ", v)
		}

	} else {
		fmt.Println("Json in valid")
	}

}
