package main

import (
	"fmt"
	"time"
)

// Simple channel communication
func sendData(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i
		fmt.Printf("Sent: %d\n", i)
		time.Sleep(100 * time.Millisecond)
	}
	close(ch)
}

// Buffered channel example
func producer(ch chan int, id int) {
	for i := 0; i < 3; i++ {
		value := id*10 + i
		ch <- value
		fmt.Printf("Producer %d sent: %d\n", id, value)
	}
}

// Channel direction example
func sender(ch chan<- string) {
	ch <- "Hello"
	ch <- "World"
	close(ch)
}

func receiver(ch <-chan string) {
	for msg := range ch {
		fmt.Println("Received:", msg)
	}
}

// Select statement example
func selectExample() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from channel 1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "from channel 2"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received", msg2)
		case <-time.After(300 * time.Millisecond):
			fmt.Println("Timeout")
		}
	}
}

func main() {
	fmt.Println("=== Simple Channel ===")
	ch := make(chan int)
	go sendData(ch)

	for value := range ch {
		fmt.Printf("Received: %d\n", value)
	}

	fmt.Println("\n=== Buffered Channel ===")
	bufferedCh := make(chan int, 6)

	go producer(bufferedCh, 1)
	go producer(bufferedCh, 2)

	time.Sleep(200 * time.Millisecond)

	close(bufferedCh)
	for value := range bufferedCh {
		fmt.Printf("Consumed: %d\n", value)
	}

	fmt.Println("\n=== Channel Direction ===")
	ch2 := make(chan string)
	go sender(ch2)
	receiver(ch2)

	fmt.Println("\n=== Select Statement ===")
	selectExample()

	fmt.Println("\n=== Non-blocking Select ===")
	messages := make(chan string, 1)
	signals := make(chan bool, 1)

	select {
	case msg := <-messages:
		fmt.Println("Received message:", msg)
	default:
		fmt.Println("No message received (non-blocking)")
	}

	msg := "hello"
	select {
	case messages <- msg:
		fmt.Println("Sent message:", msg)
	default:
		fmt.Println("No message sent (non-blocking)")
	}

	signals <- true
	select {
	case sig := <-signals:
		fmt.Println("Received signal:", sig)
	default:
		fmt.Println("No signal received")
	}
}
