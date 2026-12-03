// Pointer with two variablespackage main
package main

import "fmt"

func main() {
	a, b := 100, 200

	// Create a pointer pointing to variable a
	p := &a

	// Read the value of a using pointer
	fmt.Println("Value of a:", *p)

	// Change the value of a using pointer
	*p = 150

	// Print updated a
	fmt.Println("Updated a:", a)

	// Now make pointer point to variable b
	p = &b

	// Divide b by 2 using pointer
	*p = *p / 2

	// Print updated b
	fmt.Println("Updated b:", b)
}
