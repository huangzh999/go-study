package main

import (
	"fmt"
	"time"
)

func main() {
	// Basic switch statement
	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("Start of the work week")
	case "Friday":
		fmt.Println("End of the work week")
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Midweek day")
	}

	// Switch with no condition (like if-else)
	hour := 14
	switch {
	case hour < 12:
		fmt.Println("Good morning!")
	case hour < 18:
		fmt.Println("Good afternoon!")
	default:
		fmt.Println("Good evening!")
	}

	// Switch with short statement
	switch time := time.Now().Hour(); {
	case time < 12:
		fmt.Println("It's morning")
	case time < 18:
		fmt.Println("It's afternoon")
	default:
		fmt.Println("It's evening")
	}

	// Type switch
	var value interface{} = 42
	switch v := value.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}
