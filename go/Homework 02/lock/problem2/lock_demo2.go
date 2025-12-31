package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	// Create an atomic counter
	var counter int64

	// Create a WaitGroup to wait for all goroutines to finish
	var wg sync.WaitGroup

	// Launch 10 goroutines
	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func(goroutineID int) {
			defer wg.Done()

			// Each goroutine increments the counter 1000 times using atomic operations
			for j := 0; j < 1000; j++ {
				atomic.AddInt64(&counter, 1)

				// Optional: print progress for first few iterations
				if j < 5 { // Print first 5 increments per goroutine
					currentValue := atomic.LoadInt64(&counter)
					fmt.Printf("Goroutine %d: Incremented to %d\n", goroutineID, currentValue)
				}
			}
		}(i)
	}

	// Wait for all goroutines to finish
	wg.Wait()

	// Print the final counter value
	fmt.Printf("Final counter value: %d\n", atomic.LoadInt64(&counter))

	// Expected value is 10 * 1000 = 10000
	fmt.Printf("Expected value: %d\n", 10*1000)
}
