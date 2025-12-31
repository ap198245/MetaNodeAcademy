package main

import (
	"fmt"
	"sync"
)

// Counter represents a thread-safe counter
type Counter struct {
	value int
	mutex sync.Mutex
}

// Increment increases the counter by 1
func (c *Counter) Increment() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.value++
}

// GetValue returns the current value of the counter
func (c *Counter) GetValue() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.value
}

func main() {
	// Create a counter
	counter := &Counter{value: 0}

	// Create a WaitGroup to wait for all goroutines to finish
	var wg sync.WaitGroup

	// Launch 10 goroutines
	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func(goroutineID int) {
			defer wg.Done()

			// Each goroutine increments the counter 1000 times
			for j := 0; j < 1000; j++ {
				counter.Increment()

				// Optional: print progress for first few iterations
				if j < 5 { // Print first 5 increments per goroutine
					fmt.Printf("Goroutine %d: Incremented to %d\n", goroutineID, counter.GetValue())
				}
			}
		}(i)
	}

	// Wait for all goroutines to finish
	wg.Wait()

	// Print the final counter value
	fmt.Printf("Final counter value: %d\n", counter.GetValue())

	// Expected value is 10 * 1000 = 10000
	fmt.Printf("Expected value: %d\n", 10*1000)
}
