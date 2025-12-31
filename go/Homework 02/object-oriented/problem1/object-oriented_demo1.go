package main

import (
	"fmt"
	"math"
)

// Shape interface defines the contract for geometric shapes
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle struct represents a rectangle with length and width
type Rectangle struct {
	Length float64
	Width  float64
}

// Area calculates the area of a rectangle
func (r Rectangle) Area() float64 {
	return r.Length * r.Width
}

// Perimeter calculates the perimeter of a rectangle
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Length + r.Width)
}

// Circle struct represents a circle with radius
type Circle struct {
	Radius float64
}

// Area calculates the area of a circle
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Perimeter calculates the perimeter (circumference) of a circle
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func main() {
	// Create instances of Rectangle and Circle
	rectangle := Rectangle{Length: 5.0, Width: 3.0}
	circle := Circle{Radius: 4.0}

	// Create a slice of Shape interfaces to demonstrate polymorphism
	shapes := []Shape{rectangle, circle}

	// Call Area() and Perimeter() methods on each shape
	for _, shape := range shapes {
		fmt.Printf("Area: %.2f\n", shape.Area())
		fmt.Printf("Perimeter: %.2f\n", shape.Perimeter())
		fmt.Println("---")
	}

	// Alternatively, call methods directly on each instance
	fmt.Printf("Rectangle Area: %.2f, Perimeter: %.2f\n", rectangle.Area(), rectangle.Perimeter())
	fmt.Printf("Circle Area: %.2f, Perimeter: %.2f\n", circle.Area(), circle.Perimeter())
}
