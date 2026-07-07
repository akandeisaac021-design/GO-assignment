//Ticket Booking-app

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	reader := bufio.NewReader(os.Stdin)

	var conferenceName = "Go Conference"
	const conferenceTickets int = 50
	var availableSpots uint = 50
	var bookings = []string{}

	for {

		fmt.Printf("The whole array: %v", bookings)
		fmt.Printf("The first value : %v ", bookings)
		fmt.Printf("The array type is : %T", bookings)
		fmt.Printf("Array length: %v", len(bookings))

		fmt.Printf("conferenceTickets is %T, remaining tickets is %T", conferenceTickets, availableSpots)

		fmt.Printf("Welcome to %v booking application\n", conferenceName)
		fmt.Printf("We have total of %v tickets and %v are still available.\n", conferenceTickets, availableSpots)
		fmt.Println("Get your tickets here to attend")

		fmt.Print("Enter your FullName ==>")
		userName, _ := reader.ReadString('\n')
		userName = strings.TrimSpace(userName)

		var email string
		fmt.Print("Enter your Email ==>")
		fmt.Scanln(&email)

		var numberOfTickets uint
		fmt.Print("Enter the amount of Tickets ==>")
		fmt.Scanln(&numberOfTickets)

		for {

			if numberOfTickets > 50 {

				fmt.Printf("We only have %v tickets remaining \n", availableSpots)
				fmt.Print("Enter the amount of Tickets ==>")
				fmt.Scanln(&numberOfTickets)

			} else if numberOfTickets < 1 {

				fmt.Println("No Tickets or Negative Tickets can't be booked")
				fmt.Printf("We have %v tickets remaining \n", availableSpots)
				fmt.Print("Enter the amount of Tickets ==>")
				fmt.Scanln(&numberOfTickets)

			} else {
				break
			}

		}

		bookings = append(bookings, userName)

		availableSpots -= numberOfTickets

		firstNames := []string{}

		for _, booking := range bookings {

			var names = strings.Fields(booking)
			var firstName = names[0]
			firstNames = append(firstNames, firstName)
		}

		if availableSpots <= 0 {

			fmt.Println("Our conference is booked out")
			break
		}

	}

}
