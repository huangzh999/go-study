package main

import "fmt"

func main() {
	// Basic types
	var i int = 42
	var f float64 = 3.14
	var b bool = true
	var s string = "Hello"

	fmt.Printf("i: %v (type: %T)\n", i, i)
	fmt.Printf("f: %v (type: %T)\n", f, f)
	fmt.Printf("b: %v (type: %T)\n", b, b)
	fmt.Printf("s: %v (type: %T)\n", s, s)

	// Type conversion
	var x int = 10
	var y float64 = float64(x)
	fmt.Printf("\nType conversion: int %v to float64 %v\n", x, y)

	// Zero values
	var zeroInt int
	var zeroFloat float64
	var zeroBool bool
	var zeroString string

	fmt.Println("\nZero values:")
	fmt.Printf("int: %v\n", zeroInt)
	fmt.Printf("float64: %v\n", zeroFloat)
	fmt.Printf("bool: %v\n", zeroBool)
	fmt.Printf("string: %q\n", zeroString)
}
