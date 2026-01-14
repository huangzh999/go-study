package main

import "fmt"

func main() {
	// Array declaration
	var numbers [5]int
	numbers[0] = 1
	numbers[1] = 2
	numbers[2] = 3
	numbers[3] = 4
	numbers[4] = 5

	fmt.Println("Array:", numbers)
	fmt.Println("Length:", len(numbers))

	// Array literal
	fruits := [3]string{"apple", "banana", "cherry"}
	fmt.Println("Fruits:", fruits)

	// Array with inferred length
	colors := [...]string{"red", "green", "blue"}
	fmt.Println("Colors:", colors)

	// Iterating over array
	fmt.Println("\nIterating over numbers:")
	for i, v := range numbers {
		fmt.Printf("Index %d: %d\n", i, v)
	}
}
