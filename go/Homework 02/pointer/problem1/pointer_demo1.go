package main

import "fmt"

// increaseByTen receives an integer pointer as parameter and increases the value it points to by 10
func increaseByTen(ptr *int) {
	*ptr += 10
}

func main() {
	// Initialize a variable
	value := 5

	fmt.Printf("Original value: %d\n", value)

	// Pass the address of the variable to the function
	increaseByTen(&value)

	fmt.Printf("Value after calling increaseByTen: %d\n", value)
}
