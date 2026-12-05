package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Grade string
}

func main() {
	// Create a Student using named fields
	s := Student{
		Name: "Ethan",
		Age:  26,
	}

	// Print complete student information
	fmt.Println(s)

	// Access individual fields
	fmt.Println("Name:", s.Name)
	fmt.Println("Age:", s.Age)
	fmt.Println("Grade:", s.Grade)
}
