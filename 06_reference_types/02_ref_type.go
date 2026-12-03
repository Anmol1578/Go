//Example 1: Basic pointer (read and modify a value)

package main

import "fmt"

func main() {
	age := 25

	// &age gives the memory address of age
	p := &age

	// *p reads the value stored at that memory address
	fmt.Println("Original age:", *p)

	// Modify age through the pointer
	*p = 30

	// Check the updated value of age
	fmt.Println("Updated age:", age)

	// Print the memory address of age
	fmt.Println("Memory address:", p)
}
