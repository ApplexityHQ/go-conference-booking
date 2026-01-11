package main

import (
	"fmt"
	"sync"
	"time"
)

const conferenceTickets = 50

var conferenceName = "Go Conference"

var remainingTickets uint = conferenceTickets
var bookings = make([]UserData, 0)

var wg = sync.WaitGroup{}
var mutex = sync.Mutex{}

// -------------------- Data Model --------------------

type UserData struct {
	firstName   string
	lastName    string
	email       string
	ticketNames []string
}

// -------------------- Main --------------------

func main() {
	greetUsers()

	for {
		if remainingTickets == 0 {
			break
		}

		firstName, lastName, email, userTickets := getUserInput()

		isValidName, isValidEmail, isValidTicketNumber :=
			validateUserInput(firstName, lastName, email, userTickets)

		if !isValidName || !isValidEmail || !isValidTicketNumber {
			printValidationErrors(isValidName, isValidEmail, isValidTicketNumber)
			continue
		}

		ticketNames := getTicketHolderNames(userTickets)
		bookTicket(userTickets, firstName, lastName, email, ticketNames)

		wg.Add(1)
		go sendTicket(userTickets, firstName, lastName, email, ticketNames)

		if !askToContinue() {
			break
		}
	}

	wg.Wait()
	showExitScreen()
}

// -------------------- UI --------------------

func greetUsers() {
	fmt.Println("==========================================")
	fmt.Printf("🎟️  Welcome to %v Booking System\n", conferenceName)
	fmt.Println("==========================================")
	fmt.Printf("Total Tickets     : %v\n", conferenceTickets)
	fmt.Printf("Tickets Available : %v\n", remainingTickets)
	fmt.Println("------------------------------------------")
	fmt.Println("Book your seats now 🚀")
	fmt.Println()
}

func printValidationErrors(isValidName, isValidEmail, isValidTicketNumber bool) {
	fmt.Println("❌ Invalid Input")
	if !isValidName {
		fmt.Println("   • Name must be at least 2 characters")
	}
	if !isValidEmail {
		fmt.Println("   • Email must contain @")
	}
	if !isValidTicketNumber {
		fmt.Println("   • Not enough tickets available")
	}
	fmt.Println("------------------------------------------")
}

func askToContinue() bool {
	var choice string
	fmt.Print("🔁 Want to purchase more tickets? (y/n): ")
	fmt.Scan(&choice)
	fmt.Println()
	return choice == "y" || choice == "Y"
}

func showExitScreen() {
	fmt.Println()
	fmt.Println("==========================================")
	fmt.Println("🎉 Go Conference Booking Complete!")
	fmt.Println("------------------------------------------")
	fmt.Printf("📊 Total Tickets Sold : %v\n", conferenceTickets-remainingTickets)
	fmt.Printf("👥 Total Bookings     : %v\n", len(bookings))
	fmt.Println("------------------------------------------")
	fmt.Println("🙏 Thank you for booking with us")
	fmt.Println("💻 Powered by Go Concurrency Engine")
	fmt.Println("🚀 See you next year!")
	fmt.Println("==========================================")
}

// -------------------- Input --------------------

func getUserInput() (string, string, string, uint) {
	var firstName, lastName, email string
	var userTickets uint

	fmt.Println("📝 Enter booking details")
	fmt.Print("👉 First Name: ")
	fmt.Scan(&firstName)

	fmt.Print("👉 Last Name: ")
	fmt.Scan(&lastName)

	fmt.Print("👉 Email: ")
	fmt.Scan(&email)

	fmt.Print("👉 Number of Tickets: ")
	fmt.Scan(&userTickets)

	fmt.Println("------------------------------------------")
	return firstName, lastName, email, userTickets
}

func getTicketHolderNames(count uint) []string {
	names := make([]string, count)

	for i := 0; i < int(count); i++ {
		fmt.Printf("👤 Enter name for ticket #%d: ", i+1)
		fmt.Scan(&names[i])
	}

	fmt.Println("------------------------------------------")
	return names
}

// -------------------- Core Logic --------------------

func bookTicket(userTickets uint, firstName, lastName, email string, ticketNames []string) {
	mutex.Lock()
	defer mutex.Unlock()

	remainingTickets -= userTickets

	user := UserData{
		firstName:   firstName,
		lastName:    lastName,
		email:       email,
		ticketNames: ticketNames,
	}

	bookings = append(bookings, user)

	fmt.Println("✅ Booking Confirmed!")
	fmt.Printf("👤 Buyer   : %v %v\n", firstName, lastName)
	fmt.Printf("🎫 Tickets : %v\n", userTickets)
	fmt.Println("🎟 Ticket Holders:")
	for i, name := range ticketNames {
		fmt.Printf("   %d. %s\n", i+1, name)
	}
	fmt.Printf("📧 Email   : %v\n", email)
	fmt.Printf("📦 Remaining Tickets: %v\n", remainingTickets)
	fmt.Println("------------------------------------------")
}

// -------------------- Async Email --------------------

func sendTicket(userTickets uint, firstName, lastName, email string, ticketNames []string) {
	time.Sleep(10 * time.Second)

	fmt.Println("📤 Sending Email...")
	fmt.Println("==========================================")
	fmt.Printf("To: %v\n", email)
	fmt.Printf("Subject: Your Go Conference Tickets\n\n")
	fmt.Printf("Hello %v %v,\n\nYou have successfully booked %v tickets.\n\n",
		firstName, lastName, userTickets)

	fmt.Println("Ticket Holders:")
	for i, name := range ticketNames {
		fmt.Printf("  %d. %s\n", i+1, name)
	}

	fmt.Println("\nEnjoy the conference 🚀")
	fmt.Println("==========================================")
	fmt.Println("📬 Email sent successfully!")

	wg.Done()
}
