package main

import (
	"errors"
	"fmt"
	"os"
)

// Custom error type
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// Function that returns an error
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Function with formatted error
func validateAge(age int) error {
	if age < 0 {
		return fmt.Errorf("invalid age: %d (must be non-negative)", age)
	}
	if age > 150 {
		return fmt.Errorf("invalid age: %d (must be less than 150)", age)
	}
	return nil
}

// Function with custom error
func validateUser(name string, email string) error {
	if name == "" {
		return &ValidationError{
			Field:   "name",
			Message: "name cannot be empty",
		}
	}
	if email == "" {
		return &ValidationError{
			Field:   "email",
			Message: "email cannot be empty",
		}
	}
	return nil
}

// Error wrapping (Go 1.13+)
func readConfig(filename string) error {
	_, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}
	return nil
}

// Sentinel errors
var (
	ErrNotFound     = errors.New("item not found")
	ErrUnauthorized = errors.New("unauthorized access")
)

func findUser(id int) error {
	if id < 0 {
		return ErrNotFound
	}
	return nil
}

func main() {
	fmt.Println("=== Basic Error Handling ===")
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 2 =", result)
	}

	result, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	fmt.Println("\n=== Formatted Errors ===")
	if err := validateAge(25); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Age 25 is valid")
	}

	if err := validateAge(-5); err != nil {
		fmt.Println("Error:", err)
	}

	if err := validateAge(200); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n=== Custom Errors ===")
	if err := validateUser("John", "john@example.com"); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("User validation passed")
	}

	if err := validateUser("", "john@example.com"); err != nil {
		fmt.Println("Error:", err)
		if validationErr, ok := err.(*ValidationError); ok {
			fmt.Printf("Field with error: %s\n", validationErr.Field)
		}
	}

	fmt.Println("\n=== Error Wrapping ===")
	if err := readConfig("nonexistent.txt"); err != nil {
		fmt.Println("Error:", err)

		// Unwrap error
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("Error is related to file not existing")
		}
	}

	fmt.Println("\n=== Sentinel Errors ===")
	if err := findUser(10); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("User found")
	}

	err = findUser(-1)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("User not found (sentinel error matched)")
	}

	fmt.Println("\n=== Panic and Recover ===")
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()

	fmt.Println("About to panic...")
	panic("something went wrong!")
	fmt.Println("This won't be printed")
}
