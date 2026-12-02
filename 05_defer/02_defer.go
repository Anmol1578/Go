package main

import "fmt"

func main() {
	fmt.Println("counting")

	// Defer stored in Stack with execute only after main function

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("Done")
}
