package main

import "fmt"

type Student struct {
	Name  string
	Age   int
	Marks int
}

// 1. Defining Method
func (s Student) Display() {
	fmt.Println("Name:", s.Name)
	fmt.Println("Age:", s.Age)
	fmt.Println("Marks:", s.Marks)
}

// 2. Value Receiver
func (s Student) UpdateMarks(marks int) {
	s.Marks = marks
	fmt.Println("Marks inside Value Receiver:", s.Marks)
}

// 3. Pointer Receiver
func (s *Student) UpdateAge(age int) {
	s.Age = age
	fmt.Println("Age inside Pointer Receiver:", s.Age)
}

func main() {

	// Creating Student
	student := Student{
		Name:  "Avinash",
		Age:   25,
		Marks: 80,
	}

	// Calling Display Method
	fmt.Println("----- Student Details -----")
	student.Display()

	// Calling Value Receiver
	fmt.Println("\n----- Value Receiver -----")
	student.UpdateMarks(95)
	fmt.Println("Original Marks:", student.Marks)

	// Calling Pointer Receiver
	fmt.Println("\n----- Pointer Receiver -----")
	student.UpdateAge(26)
	fmt.Println("Original Age:", student.Age)

	// Final Student Details
	fmt.Println("\n----- Final Details -----")
	student.Display()
}
