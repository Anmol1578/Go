package main

import (
	"fmt"
	"time"
)

// 1. Returning an Anonymous Function
func createCounter() func() int {

	count := 0

	return func() int {
		count++
		return count
	}
}

// 2. Nested Anonymous Functions
func studentResult(name string, marks []int) {

	fmt.Println("\nStudent:", name)

	// Outer anonymous function
	calculate := func() int {

		total := 0

		// Inner anonymous function
		addMarks := func(mark int) {
			total += mark
		}

		for _, mark := range marks {
			addMarks(mark)
		}

		return total
	}

	total := calculate()
	average := float64(total) / float64(len(marks))

	fmt.Println("Total Marks:", total)
	fmt.Println("Average:", average)
}

// 3. Callback Function
func processResult(
	name string,
	marks int,
	callback func(string, int),
) {
	callback(name, marks)
}

func main() {

	fmt.Println("===== ADVANCED ANONYMOUS FUNCTIONS =====")

	// 1. CLOSURES
	fmt.Println("\n1. CLOSURES")

	counter := createCounter()

	fmt.Println("Counter:", counter())
	fmt.Println("Counter:", counter())
	fmt.Println("Counter:", counter())

	// 2. CALLBACK FUNCTIONS
	fmt.Println("\n2. CALLBACK FUNCTIONS")

	processResult("Avinash", 85, func(name string, marks int) {
		fmt.Println(name, "scored", marks, "marks")
	})

	// 3. NESTED ANONYMOUS FUNCTIONS
	fmt.Println("\n3. NESTED ANONYMOUS FUNCTIONS")

	studentResult("Rahul", []int{80, 90, 85})

	// 4. RETURNING ANONYMOUS FUNCTIONS
	fmt.Println("\n4. RETURNING FUNCTIONS")

	multiplier := func(factor int) func(int) int {

		return func(number int) int {
			return number * factor
		}
	}

	double := multiplier(2)
	triple := multiplier(3)

	fmt.Println("Double:", double(10))
	fmt.Println("Triple:", triple(10))

	// 5. GOROUTINES WITH ANONYMOUS FUNCTIONS
	fmt.Println("\n5. GOROUTINES")

	go func() {
		fmt.Println("Background task is running...")
	}()

	time.Sleep(100 * time.Millisecond)

	// 6. CHANNELS WITH ANONYMOUS FUNCTIONS
	fmt.Println("\n6. CHANNELS")

	result := make(chan int)

	go func() {

		total := 0

		marks := []int{70, 80, 90}

		for _, mark := range marks {
			total += mark
		}

		result <- total
	}()

	finalResult := <-result

	fmt.Println("Total Marks from Goroutine:", finalResult)

	fmt.Println("\n===== PROGRAM COMPLETED =====")
}
