package main

import "fmt"

func main() {
	// Simple if statement
	age := 20
	if age >= 18 {
		fmt.Println("You are an adult")
	}

	// If-else statement
	temperature := 25
	if temperature > 30 {
		fmt.Println("It's hot outside")
	} else {
		fmt.Println("The weather is nice")
	}

	// If-else if-else statement
	score := 85
	if score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		fmt.Println("Grade: B")
	} else if score >= 70 {
		fmt.Println("Grade: C")
	} else {
		fmt.Println("Grade: F")
	}

	// If with short statement
	if num := 10; num%2 == 0 {
		fmt.Printf("%d is even\n", num)
	} else {
		fmt.Printf("%d is odd\n", num)
	}
}
