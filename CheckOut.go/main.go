package main

import "fmt"

func main() {
	var productName string
	var amountPurchased uint
	var productPurchased []string
	var amountOfProductsPurchased []uint
	var productPrice float64
	var productPrices []float64

	for {

		var choice string

		fmt.Print("Enter product name:")
		fmt.Scanln(&productName)
		productPurchased = append(productPurchased, productName)

		fmt.Println("Enter product Price ==>")
		fmt.Scanln(&productPrice)
		productPrices = append(productPrices, productPrice)

		fmt.Print("Enter amount purchased:")
		fmt.Scanln(&amountPurchased)
		amountOfProductsPurchased = append(amountOfProductsPurchased, amountPurchased)

		fmt.Printf("Product: %s\nAmount: %d\n", productName, amountPurchased)

		fmt.Print("Any other Items (Y/N)==>")
		fmt.Scanln(&choice)

		if choice != "Y" && choice != "y" {
			break
		}

	}

	for index := 0; index < len(productPurchased); index++ {

		fmt.Println("Product ==>", productPurchased[index], " Amount ==>", amountOfProductsPurchased[index], "Total Price ==>", productPrices[index]*float64(amountOfProductsPurchased[index]))
	}

}
