package main

import "fmt"

func main() {
	// Map declaration with make
	var ages map[string]int
	ages = make(map[string]int)

	// Adding elements
	ages["Alice"] = 25
	ages["Bob"] = 30
	ages["Charlie"] = 35

	fmt.Println("Ages:", ages)

	// Map literal
	scores := map[string]int{
		"Math":    95,
		"English": 88,
		"Science": 92,
	}
	fmt.Println("\nScores:", scores)

	// Accessing elements
	fmt.Println("Math score:", scores["Math"])

	// Checking if key exists
	value, exists := scores["History"]
	if exists {
		fmt.Println("History score:", value)
	} else {
		fmt.Println("History score not found")
	}

	// Deleting elements
	delete(scores, "English")
	fmt.Println("\nAfter deleting English:", scores)

	// Iterating over map
	fmt.Println("\nIterating over ages:")
	for name, age := range ages {
		fmt.Printf("%s is %d years old\n", name, age)
	}

	// Length of map
	fmt.Println("\nNumber of scores:", len(scores))
}
