package main

import (
	"fmt"
)

type HTTPError struct {
	statusCode int
	message    string
}
type CodedError interface {
	error
	Code() int
}

func (e HTTPError) Code() int {
	return e.statusCode
}
func (e HTTPError) Error() string {
	return e.message
}

func risky() error {
	return HTTPError{statusCode: 403, message: "Forbidden"}
}
func main() {
	err := risky()
	// Try to see if err is a CodedError
	e, ok := err.(CodedError)

	if ok {
		fmt.Println("Got coded error:")
		fmt.Println("Code:", e.Code())
		fmt.Println("Message:", e.Error())
	} else {
		fmt.Println("Unknown error:", err)
	}

}
