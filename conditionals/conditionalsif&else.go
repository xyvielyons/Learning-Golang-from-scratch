package main

import "fmt"

func main() {
	const height = 10

	if height > 4 {
		fmt.Printf("height is taller")
	} else {
		fmt.Printf("height is not tall")
	}

	var insufficientFundMessage string = "Purchase failed. Insufficient funds."
	var purchaseSuccessMessage string = "Purchase successful."
	var accountBalance float64 = 100.0
	var bulkMessageCost float64 = 75.0
	var isPremiumUser bool = true
	var discountRate float64 = 0.10
	var finalCost float64

	finalCost = bulkMessageCost
	if isPremiumUser {
		finalCost = bulkMessageCost - (bulkMessageCost * discountRate)
	}
	if accountBalance > finalCost {
		accountBalance = accountBalance - finalCost
		fmt.Print(purchaseSuccessMessage)
	} else {
		fmt.Print(insufficientFundMessage)
	}

	// don't edit above this line

	// ?

	// don't edit below this line

	fmt.Println("Account balance:", accountBalance)
}
