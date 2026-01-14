package main

import "fmt"

// Person struct
type Person struct {
	Name string
	Age  int
	City string
}

// Method on struct
func (p Person) Greet() {
	fmt.Printf("Hi, I'm %s from %s\n", p.Name, p.City)
}

// Method with pointer receiver (can modify the struct)
func (p *Person) HaveBirthday() {
	p.Age++
}

// Embedded struct
type Employee struct {
	Person
	EmployeeID int
	Department string
}

func main() {
	// Creating struct
	person1 := Person{
		Name: "Alice",
		Age:  25,
		City: "New York",
	}
	fmt.Println("Person 1:", person1)

	// Short declaration
	person2 := Person{"Bob", 30, "San Francisco"}
	fmt.Println("Person 2:", person2)

	// Zero value
	var person3 Person
	fmt.Println("Person 3 (zero value):", person3)

	// Accessing fields
	fmt.Println("\nAccessing fields:")
	fmt.Println("Name:", person1.Name)
	fmt.Println("Age:", person1.Age)

	// Calling methods
	fmt.Println("\nCalling methods:")
	person1.Greet()

	// Pointer receiver method
	fmt.Println("Before birthday:", person1.Age)
	person1.HaveBirthday()
	fmt.Println("After birthday:", person1.Age)

	// Embedded struct
	emp := Employee{
		Person: Person{
			Name: "Charlie",
			Age:  28,
			City: "Boston",
		},
		EmployeeID: 12345,
		Department: "Engineering",
	}
	fmt.Println("\nEmployee:", emp)
	fmt.Println("Employee name:", emp.Name) // Accessing embedded field
	emp.Greet()                             // Calling embedded method

	// Anonymous struct
	point := struct {
		X int
		Y int
	}{10, 20}
	fmt.Println("\nAnonymous struct (point):", point)
}
