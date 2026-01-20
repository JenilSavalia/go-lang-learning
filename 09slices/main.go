package main

import (
	"fmt"
	"sort"
)

func main() {
	var list = []string{"jfdkn"}

	list = append(list, "fjdnjn", "rdbubfdr", "jhdsfbjhsbd")
	fmt.Println(list)
	// [jfdkn fjdnjn rdbubfdr]

	// list = append(list[1:])
	// [fjdnjn rdbubfdr]
	// fmt.Println(list)

	// list[start_index (inclusive) : ending_index (exclusive)]

	list = append(list[1:3])
	fmt.Println(list)
	// [fjdnjn rdbubfdr]

	highScores := make([]int, 4)

	highScores[0] = 1
	highScores[1] = 895
	highScores[2] = 6655
	highScores[3] = 155
	// highScores[4] = 155
	// this will give us out of range error

	// this will make memory allocation again
	highScores = append(highScores, 7554, 489)

	fmt.Println(highScores)

	sort.Ints(highScores)

	fmt.Println(highScores)

	// how remove a value from slice based on index

	var courses = []string{"js", "react", "node", "go", "git"}

	fmt.Println(courses)

	var index int = 2 // node to be removed

	fmt.Println(len(courses))
	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println(len(courses))
	fmt.Println(courses)
	// [js react go git]

}
