package main

import "fmt"

func main() {
	var myInts [3]int

	myInts[0] = 121
	myInts[1] = 123
	myInts[2] = 134
	fmt.Println(myInts)

	numbers := [5]int{1, 2, 3, 4, 5}
	fmt.Println(numbers)
}
