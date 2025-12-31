package main

import "fmt"

// multiplyByTwo receives an integer slice pointer as parameter and multiplies each element by 2
func multiplyByTwo(slicePtr *[]int) {
	for i := range *slicePtr {
		(*slicePtr)[i] *= 2
	}
}

func main() {
	// Initialize a slice
	numbers := []int{1, 2, 3, 4, 5}

	fmt.Printf("Original slice: %v\n", numbers)

	// Pass the address of the slice to the function
	multiplyByTwo(&numbers)

	fmt.Printf("Slice after calling multiplyByTwo: %v\n", numbers)
}
