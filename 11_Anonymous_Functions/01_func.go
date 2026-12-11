package main

import (
	"fmt"
	"time"
)

func main() {

	// 1. Basic Anonymous Function
	fmt.Println("1. Basic Anonymous Function")

	func() {
		fmt.Println("Hello, Welcome to Golang!")
	}()

	// 2. Anonymous Function with Parameters
	fmt.Println("\n2. Anonymous Function with Parameters")

	func(name string) {
		fmt.Println("Hello", name)
	}("Avinash")

	// 3. Anonymous Function with Return Value
	fmt.Println("\n3. Anonymous Function with Return Value")

	sum := func(a int, b int) int {
		return a + b
	}

	fmt.Println("Sum:", sum(10, 20))

	// 4. Assigning Anonymous Function to Variable
	fmt.Println("\n4. Function Assigned to Variable")

	multiply := func(a int, b int) int {
		return a * b
	}

	fmt.Println("Multiplication:", multiply(5, 4))

	// 5. Immediately Invoked Function (IIFE)
	fmt.Println("\n5. IIFE")

	func() {
		fmt.Println("This function executes immediately!")
	}()

	// 6. Closure
	fmt.Println("\n6. Closure")

	counter := 0

	increment := func() int {
		counter++
		return counter
	}

	fmt.Println("Count:", increment())
	fmt.Println("Count:", increment())
	fmt.Println("Count:", increment())

	// 7. Anonymous Function as Callback
	fmt.Println("\n7. Callback Function")

	calculate := func(a int, b int, operation func(int, int) int) {
		fmt.Println("Result:", operation(a, b))
	}

	add := func(a int, b int) int {
		return a + b
	}

	calculate(10, 20, add)

	// 8. Anonymous Function with Goroutine
	fmt.Println("\n8. Goroutine")

	done := make(chan bool)

	go func() {
		fmt.Println("Goroutine is running!")
		done <- true
	}()

	<-done

	// 9. Anonymous Function with Defer
	fmt.Println("\n9. Defer")

	func() {
		defer fmt.Println("Deferred function executed!")
		fmt.Println("Main function inside anonymous function")
	}()

	time.Sleep(100 * time.Millisecond)

	fmt.Println("\nProgram Completed!")
}
