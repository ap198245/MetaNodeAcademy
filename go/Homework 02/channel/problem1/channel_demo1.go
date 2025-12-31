package main

import (
	"fmt"
	"sync"
)

// generateNumbers generates numbers from 1 to 10 and sends them to the channel
func generateNumbers(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(ch) // Close the channel when done sending

	for i := 1; i <= 10; i++ {
		fmt.Printf("Sending number: %d\n", i)
		ch <- i // Send number to channel
	}
}

// printNumbers receives numbers from the channel and prints them
func printNumbers(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for num := range ch { // Receive numbers until channel is closed
		fmt.Printf("Received number: %d\n", num)
	}
}

func main() {
	// Create a channel to communicate between goroutines
	ch := make(chan int)

	var wg sync.WaitGroup

	// Launch the goroutines
	wg.Add(2)
	go generateNumbers(ch, &wg)
	go printNumbers(ch, &wg)

	// Wait for both goroutines to finish
	wg.Wait()
	fmt.Println("All goroutines finished")
}
