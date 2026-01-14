package main

import "fmt"

const Pi = 3.14159
const (
	StatusOK    = 200
	StatusError = 500
)

// Iota for auto-incrementing constants
const (
	Sunday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

func main() {
	fmt.Println("Pi:", Pi)
	fmt.Println("Status OK:", StatusOK)
	fmt.Println("Status Error:", StatusError)

	fmt.Println("\nDays of the week:")
	fmt.Println("Sunday:", Sunday)
	fmt.Println("Monday:", Monday)
	fmt.Println("Tuesday:", Tuesday)
	fmt.Println("Saturday:", Saturday)
}
