package main

import "fmt"

// Person struct represents a person with name and age
type Person struct {
	Name string
	Age  int
}

// Employee struct uses composition to include Person and adds EmployeeID
type Employee struct {
	Person     // Embedded Person struct (composition)
	EmployeeID string
}

// PrintInfo prints the employee's information
func (e Employee) PrintInfo() {
	fmt.Printf("Name: %s\n", e.Name)
	fmt.Printf("Age: %d\n", e.Age)
	fmt.Printf("Employee ID: %s\n", e.EmployeeID)
}

func main() {
	// Create a Person
	person := Person{Name: "John Doe", Age: 30}
	fmt.Printf("Person: %+v\n", person)
	fmt.Println("---")

	// Create an Employee using composition
	employee := Employee{
		Person:     Person{Name: "Jane Smith", Age: 28},
		EmployeeID: "EMP001",
	}

	// Print employee info using the PrintInfo method
	employee.PrintInfo()
	fmt.Println("---")

	// Access embedded Person fields directly
	fmt.Printf("Employee's Name: %s\n", employee.Name)
	fmt.Printf("Employee's Age: %d\n", employee.Age)
	fmt.Printf("Employee's ID: %s\n", employee.EmployeeID)
	fmt.Println("---")

	// Create another employee
	employee2 := Employee{
		Person:     Person{Name: "Bob Johnson", Age: 35},
		EmployeeID: "EMP002",
	}

	// Print employee info using the PrintInfo method
	employee2.PrintInfo()
}
