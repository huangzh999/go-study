package main

import (
	"fmt"
	"sync"
	"time"
)

// Simple goroutine
func sayHello(name string) {
	for i := 0; i < 3; i++ {
		fmt.Printf("Hello from %s (iteration %d)\n", name, i+1)
		time.Sleep(100 * time.Millisecond)
	}
}

// Goroutine with WaitGroup
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(200 * time.Millisecond)
	fmt.Printf("Worker %d done\n", id)
}

// Function that returns a value
func compute(n int, wg *sync.WaitGroup, results map[int]int, mu *sync.Mutex) {
	defer wg.Done()
	result := n * n
	time.Sleep(100 * time.Millisecond)

	// Use mutex to safely update map
	mu.Lock()
	results[n] = result
	mu.Unlock()
}

func main() {
	fmt.Println("=== Simple Goroutines ===")
	go sayHello("goroutine 1")
	go sayHello("goroutine 2")
	sayHello("main")
	time.Sleep(400 * time.Millisecond)

	fmt.Println("\n=== WaitGroup Example ===")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	wg.Wait()
	fmt.Println("All workers completed")

	fmt.Println("\n=== Goroutines with Mutex ===")
	var wg2 sync.WaitGroup
	var mu sync.Mutex
	results := make(map[int]int)

	numbers := []int{1, 2, 3, 4, 5}
	for _, n := range numbers {
		wg2.Add(1)
		go compute(n, &wg2, results, &mu)
	}

	wg2.Wait()
	fmt.Println("Results:", results)

	fmt.Println("\n=== Anonymous Goroutine ===")
	var wg3 sync.WaitGroup
	wg3.Add(1)
	go func() {
		defer wg3.Done()
		fmt.Println("Anonymous goroutine executed")
	}()
	wg3.Wait()
}
