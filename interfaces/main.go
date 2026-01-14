package main

import (
	"fmt"
	"math"
)

// Shape interface
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle struct
type Rectangle struct {
	Width  float64
	Height float64
}

// Circle struct
type Circle struct {
	Radius float64
}

// Rectangle implements Shape interface
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Circle implements Shape interface
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Function that works with any Shape
func printShapeInfo(s Shape) {
	fmt.Printf("Area: %.2f\n", s.Area())
	fmt.Printf("Perimeter: %.2f\n", s.Perimeter())
}

// Empty interface example
func describe(i interface{}) {
	fmt.Printf("Type: %T, Value: %v\n", i, i)
}

// Type assertion
func checkType(i interface{}) {
	value, ok := i.(string)
	if ok {
		fmt.Printf("String value: %s\n", value)
	} else {
		fmt.Println("Not a string")
	}
}

func main() {
	// Creating shapes
	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 7}

	fmt.Println("Rectangle:")
	printShapeInfo(rect)

	fmt.Println("\nCircle:")
	printShapeInfo(circle)

	// Slice of interfaces
	shapes := []Shape{rect, circle}
	fmt.Println("\nAll shapes:")
	for i, shape := range shapes {
		fmt.Printf("\nShape %d:\n", i+1)
		printShapeInfo(shape)
	}

	// Empty interface
	fmt.Println("\nEmpty interface examples:")
	describe(42)
	describe("hello")
	describe(true)
	describe(3.14)

	// Type assertion
	fmt.Println("\nType assertion:")
	checkType("Go programming")
	checkType(123)

	// Type switch
	fmt.Println("\nType switch:")
	values := []interface{}{42, "hello", 3.14, true}
	for _, v := range values {
		switch value := v.(type) {
		case int:
			fmt.Printf("Integer: %d\n", value)
		case string:
			fmt.Printf("String: %s\n", value)
		case float64:
			fmt.Printf("Float: %.2f\n", value)
		case bool:
			fmt.Printf("Boolean: %t\n", value)
		default:
			fmt.Printf("Unknown type: %T\n", value)
		}
	}
}
