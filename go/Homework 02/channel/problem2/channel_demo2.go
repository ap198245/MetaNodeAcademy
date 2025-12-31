package main

import (
	"fmt"
	"sync"
)

// producer sends 100 integers to the buffered channel
func producer(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch) // Close the channel when done sending

	for i := 1; i <= 100; i++ {
		ch <- i      // Send number to channel
		if i <= 10 { // Print first 10 for demonstration
			fmt.Printf("Producer sent: %d\n", i)
		} else if i > 90 { // Print last 10 for demonstration
			fmt.Printf("Producer sent: %d\n", i)
		}
	}
	fmt.Println("Producer finished sending 100 integers")
}

// consumer receives integers from the buffered channel and prints them
func consumer(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	count := 0
	for num := range ch { // Receive numbers until channel is closed
		count++
		if count <= 10 { // Print first 10 for demonstration
			fmt.Printf("Consumer received: %d\n", num)
		} else if count > 90 { // Print last 10 for demonstration
			fmt.Printf("Consumer received: %d\n", num)
		}
	}
	fmt.Printf("Consumer finished receiving %d integers\n", count)
}

func main() {
	// Create a buffered channel with capacity of 10
	bufferedCh := make(chan int, 10)

	var wg sync.WaitGroup

	// Launch producer and consumer goroutines
	wg.Add(2)
	go producer(bufferedCh, &wg)
	go consumer(bufferedCh, &wg)

	// Wait for both goroutines to finish
	wg.Wait()
	fmt.Println("All goroutines finished")
}
