package main

import "fmt"

type Employee struct {
	Name   string
	Age    int
	Salary float64
}

func main() {
	// Create an empty Employee struct
	e := Employee{}

	// Print default zero values
	fmt.Println(e)

	// Assign values later
	e.Name = "Ethan"
	e.Age = 25
	e.Salary = 45000.50

	// Print updated Employee
	fmt.Println(e)
}
