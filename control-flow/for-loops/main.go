package main

import "fmt"

func main() {
	// Basic for loop
	fmt.Println("Counting from 1 to 5:")
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// For loop as while
	fmt.Println("\nCounting down:")
	count := 5
	for count > 0 {
		fmt.Println(count)
		count--
	}

	// Infinite loop with break
	fmt.Println("\nInfinite loop with break:")
	n := 0
	for {
		if n >= 3 {
			break
		}
		fmt.Println("Iteration:", n)
		n++
	}

	// Continue statement
	fmt.Println("\nSkipping even numbers:")
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println(i)
	}

	// Range over slice
	fmt.Println("\nIterating over slice:")
	numbers := []int{10, 20, 30, 40, 50}
	for index, value := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}

	// Range with only value
	fmt.Println("\nSum of numbers:")
	sum := 0
	for _, value := range numbers {
		sum += value
	}
	fmt.Println("Sum:", sum)
}
