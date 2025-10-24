package main

import "fmt"

type car struct {
	Make       string
	Model      string
	Height     string
	Width      string
	FrontWheel FrontWheel
}

type FrontWheel struct {
	Radius   int
	Material int
}

func main() {
	myCar := car{}
	myCar.Height = "34"
	myCar.FrontWheel.Radius = 32

	fmt.Println(myCar.FrontWheel.Radius)

	mySecondCar := struct {
		Make  string
		Model string
	}{
		Make:  "tesla",
		Model: "model 3",
	}
	fmt.Println(mySecondCar.Model)

}
