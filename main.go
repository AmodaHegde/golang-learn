package main

import "fmt"

func main() {

	conferenceName := "Go conference"
	const conferenceValue int = 50
	var remainingTickets = 50

	fmt.Printf("Welcome to %v booking application.\n", conferenceName)
	fmt.Printf("We have a total of %v tickets, and %v are avialable.\n", conferenceValue, remainingTickets)
	fmt.Println("Get your tickets.\n")

	var userName string
	var userTickets int
	//ask user for name
	fmt.Scan(&userName)
	fmt.Scan(&userTickets)

	userTickets = 3
	fmt.Printf("User %v userName booked %v tickets\n", userName, userTickets)

}
