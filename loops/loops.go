package main

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println(i)
	}

	for i := 30; i < 40; i++ {
		if i == 35 {
			break
		}
		fmt.Println(i)
	}
	//prints from 0 through 9
	planetHeight := 1

	for planetHeight < 5 {
		fmt.Println("still growing! current height:", planetHeight)
		planetHeight++
	}
	fmt.Println("plant has grown to ", planetHeight, "inches")
}
