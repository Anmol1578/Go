package main

import "fmt"

func main() {

	// 1. Creating a slice
	numbers := []int{10, 20, 30, 40, 50}

	fmt.Println("Original Slice:", numbers)

	// 2. Accessing elements
	fmt.Println("First Element:", numbers[0])
	fmt.Println("Third Element:", numbers[2])

	// 3. Modifying an element
	numbers[1] = 100
	fmt.Println("After Modification:", numbers)

	// 4. Adding elements
	numbers = append(numbers, 60, 70)
	fmt.Println("After Append:", numbers)

	// 5. Length and Capacity
	fmt.Println("Length:", len(numbers))
	fmt.Println("Capacity:", cap(numbers))

	// 6. Iterating through slice
	fmt.Println("\nSlice Elements:")
	for index, value := range numbers {
		fmt.Println("Index:", index, "Value:", value)
	}

	// 7. Finding sum
	sum := 0
	for _, value := range numbers {
		sum += value
	}
	fmt.Println("\nSum:", sum)

	// 8. Finding largest number
	largest := numbers[0]
	for _, value := range numbers {
		if value > largest {
			largest = value
		}
	}
	fmt.Println("Largest Number:", largest)

	// 9. Finding smallest number
	smallest := numbers[0]
	for _, value := range numbers {
		if value < smallest {
			smallest = value
		}
	}
	fmt.Println("Smallest Number:", smallest)

	// 10. Slicing
	fmt.Println("First Three Elements:", numbers[:3])
	fmt.Println("Middle Elements:", numbers[2:5])

	// 11. Removing an element (index 2)
	numbers = append(numbers[:2], numbers[3:]...)
	fmt.Println("After Removing Element:", numbers)

}
