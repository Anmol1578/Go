package main

import "fmt"

func main() {
	x, y := 10, 20

	// Create pointers for x and y
	p1 := &x
	p2 := &y

	// Store the value of x temporarily
	temp := *p1

	// Copy y's value into x
	*p1 = *p2

	// Copy the original x value into y
	*p2 = temp

	// Print swapped values
	fmt.Println("x:", x)
	fmt.Println("y:", y)
}
