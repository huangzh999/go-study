package main

import "fmt"

func main() {
	// Variable declaration with type
	var name string = "John"
	var age int = 30
	var isStudent bool = false

	// Short variable declaration
	city := "New York"
	temperature := 25.5

	// Multiple variable declaration
	var (
		country    = "USA"
		population = 331000000
	)

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("Is Student:", isStudent)
	fmt.Println("City:", city)
	fmt.Println("Temperature:", temperature)
	fmt.Println("Country:", country)
	fmt.Println("Population:", population)

	// Variable reassignment
	age = 31
	fmt.Println("Updated Age:", age)
}
