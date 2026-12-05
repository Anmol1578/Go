package main

import "fmt"

// Define a struct named Vertex
type Vertex struct {
	X int
	Y int
}

func main() {
	// Create a Vertex with X = 1 and Y = 2
	v := Vertex{1, 2}

	// Print the complete struct
	fmt.Println(v)

	// Access individual struct fields
	fmt.Println("X:", v.X)
	fmt.Println("Y:", v.Y)
}
