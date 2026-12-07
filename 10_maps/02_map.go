package main

import "fmt"

func main() {

	// Create a map
	students := make(map[string]int)

	// Add students
	students["Avinash"] = 95
	students["Rahul"] = 85
	students["Amit"] = 90

	// Print all students
	fmt.Println("All Students:")
	for name, marks := range students {
		fmt.Println(name, ":", marks)
	}

	// Access a particular student
	fmt.Println("\nAvinash's Marks:", students["Avinash"])

	// Update marks
	students["Rahul"] = 92

	fmt.Println("\nAfter Updating Rahul:")
	fmt.Println(students["Rahul"])

	// Check if student exists
	marks, exists := students["Amit"]

	if exists {
		fmt.Println("\nAmit exists. Marks:", marks)
	} else {
		fmt.Println("Student not found")
	}

	// Delete a student
	delete(students, "Amit")

	// Final result
	fmt.Println("\nFinal Student List:")
	for name, marks := range students {
		fmt.Println(name, ":", marks)
	}
}
