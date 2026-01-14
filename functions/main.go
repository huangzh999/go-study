package main

import "fmt"

// Simple function
func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// Function with return value
func add(a int, b int) int {
	return a + b
}

// Function with multiple return values
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Named return values
func swap(x, y string) (first, second string) {
	first = y
	second = x
	return
}

// Variadic function
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// Function as value
func compute(fn func(int, int) int, a, b int) int {
	return fn(a, b)
}

// Closure
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	// Calling functions
	greet("Alice")

	result := add(5, 3)
	fmt.Println("5 + 3 =", result)

	quotient, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 2 =", quotient)
	}

	a, b := swap("hello", "world")
	fmt.Printf("Swapped: %s, %s\n", a, b)

	total := sum(1, 2, 3, 4, 5)
	fmt.Println("Sum:", total)

	// Function as value
	multiply := func(x, y int) int {
		return x * y
	}
	fmt.Println("Compute with multiply:", compute(multiply, 4, 5))

	// Closure
	nextCount := counter()
	fmt.Println("Count:", nextCount())
	fmt.Println("Count:", nextCount())
	fmt.Println("Count:", nextCount())
}
