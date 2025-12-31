package main

import (
	"fmt"
	"time"
)

// printOdds prints odd numbers from 1 to 10
func printOdds() {
	for i := 1; i <= 10; i++ {
		if i%2 == 1 {
			fmt.Printf("Odd: %d\n", i)
			time.Sleep(100 * time.Millisecond) // Small delay to see the concurrent execution
		}
	}
}

// printEvens prints even numbers from 2 to 10
func printEvens() {
	for i := 2; i <= 10; i++ {
		if i%2 == 0 {
			fmt.Printf("Even: %d\n", i)
			time.Sleep(100 * time.Millisecond) // Small delay to see the concurrent execution
		}
	}
}

func main() {
	// Launch two goroutines
	go printOdds()
	go printEvens()

	// Wait for goroutines to finish
	time.Sleep(2 * time.Second)
	fmt.Println("All goroutines finished")
}
