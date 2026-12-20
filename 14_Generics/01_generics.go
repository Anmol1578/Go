package main

import "fmt"

// 1. Generic function with any constraint
func PrintValue[T any](value T) {
	fmt.Println("Value:", value)
}

// 2. Type constraint with union
type Number interface {
	int | float64
}

// 3. Generic function with custom constraint
func Add[T Number](a, b T) T {
	return a + b
}

// 4. Multiple type parameters
func Display[K comparable, V any](key K, value V) {
	fmt.Println("Key:", key, "Value:", value)
}

// 5. Comparable constraint
func Contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// 6. Generic struct
type Box[T any] struct {
	Value T
}

// 7. Generic interface
type Getter[T any] interface {
	Get() T
}

// 8. Implementing generic interface
type Storage[T any] struct {
	Data T
}

func (s Storage[T]) Get() T {
	return s.Data
}

// 9. Generic slice function
func PrintSlice[T any](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// 10. Generic map function
func PrintMap[K comparable, V any](data map[K]V) {
	for key, value := range data {
		fmt.Println(key, ":", value)
	}
}

func main() {

	fmt.Println("===== GENERIC FUNCTIONS =====")

	// Generic function
	PrintValue(100)
	PrintValue("Hello Go")
	PrintValue(10.5)

	// Type inference
	fmt.Println("Addition:", Add(10, 20))
	fmt.Println("Float Addition:", Add(2.5, 3.5))

	// Multiple type parameters
	Display("Name", "Avinash")
	Display(101, true)

	fmt.Println("\n===== COMPARABLE =====")

	numbers := []int{10, 20, 30, 40}
	fmt.Println("Found:", Contains(numbers, 20))

	fmt.Println("\n===== GENERIC STRUCT =====")

	box := Box[string]{Value: "Generics in Go"}
	fmt.Println("Box:", box.Value)

	fmt.Println("\n===== GENERIC INTERFACE =====")

	storage := Storage[int]{Data: 500}
	var getter Getter[int] = storage
	fmt.Println("Storage:", getter.Get())

	fmt.Println("\n===== GENERIC SLICE =====")

	names := []string{"Go", "Java", "Python"}
	PrintSlice(names)

	fmt.Println("\n===== GENERIC MAP =====")

	students := map[string]int{
		"Avinash": 90,
		"Rahul":   85,
		"Aman":    95,
	}

	PrintMap(students)

	fmt.Println("\nProgram completed!")
}
