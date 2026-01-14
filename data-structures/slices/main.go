package main

import "fmt"

func main() {
	// Slice declaration
	var numbers []int
	fmt.Println("Empty slice:", numbers)
	fmt.Println("Length:", len(numbers), "Capacity:", cap(numbers))

	// Make function
	slice1 := make([]int, 5)      // length 5, capacity 5
	slice2 := make([]int, 3, 10)  // length 3, capacity 10
	fmt.Println("\nSlice1:", slice1, "len:", len(slice1), "cap:", cap(slice1))
	fmt.Println("Slice2:", slice2, "len:", len(slice2), "cap:", cap(slice2))

	// Slice literal
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Println("\nFruits:", fruits)

	// Appending to slice
	fruits = append(fruits, "date", "elderberry")
	fmt.Println("After append:", fruits)

	// Slicing
	fmt.Println("\nSlicing operations:")
	fmt.Println("fruits[1:3]:", fruits[1:3])
	fmt.Println("fruits[:2]:", fruits[:2])
	fmt.Println("fruits[2:]:", fruits[2:])

	// Copy slice
	copied := make([]string, len(fruits))
	copy(copied, fruits)
	fmt.Println("\nCopied slice:", copied)

	// 2D slice
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println("\n2D slice (matrix):")
	for i, row := range matrix {
		fmt.Printf("Row %d: %v\n", i, row)
	}
}
