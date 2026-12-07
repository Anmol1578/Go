package main

import "fmt"

// Topic 8: Map with Structs
type Student struct {
	Name  string
	Age   int
	City  string
	Marks int
}

func main() {

	// Topic 1: Declaring and initializing a Map
	fmt.Println("1. Declaring and Initializing Maps")

	var students map[string]Student

	// Topic 7: Nil Maps
	fmt.Println("Is map nil?", students == nil)

	// Topic 2: Creating Maps using make()
	students = make(map[string]Student)

	// Topic 3: Adding Key-Value Pairs
	students["S101"] = Student{
		Name:  "Avinash",
		Age:   26,
		City:  "Prayagraj",
		Marks: 95,
	}

	students["S102"] = Student{
		Name:  "Rahul",
		Age:   24,
		City:  "Delhi",
		Marks: 85,
	}

	students["S103"] = Student{
		Name:  "Amit",
		Age:   25,
		City:  "Mumbai",
		Marks: 90,
	}

	// Topic 4: Accessing Map Values
	fmt.Println("\n2. Accessing Student")
	fmt.Println("Student S101:", students["S101"])

	// Updating Values
	fmt.Println("\n3. Updating Student")
	s := students["S102"]
	s.Marks = 92
	students["S102"] = s

	fmt.Println("Updated Rahul:", students["S102"])

	// Checking if a Key Exists
	fmt.Println("\n4. Checking Student")
	student, exists := students["S103"]

	if exists {
		fmt.Println("Student Found:", student.Name)
	} else {
		fmt.Println("Student Not Found")
	}

	// Topic 5: Iterating Maps using range
	fmt.Println("\n5. All Students")

	for id, student := range students {
		fmt.Println("ID:", id)
		fmt.Println("Name:", student.Name)
		fmt.Println("Age:", student.Age)
		fmt.Println("City:", student.City)
		fmt.Println("Marks:", student.Marks)
		fmt.Println("----------------")
	}

	// Topic 6: Map Length using len()
	fmt.Println("\n6. Total Students:", len(students))

	// Deleting Values
	delete(students, "S103")

	fmt.Println("After Deleting Amit:", len(students))

	// Topic 9: Nested Maps
	fmt.Println("\n7. Nested Maps")

	classes := map[string]map[string]int{
		"ClassA": {
			"Avinash": 95,
			"Rahul":   92,
		},
		"ClassB": {
			"Amit":  90,
			"Rohit": 88,
		},
	}

	for class, students := range classes {
		fmt.Println("\n", class)

		for name, marks := range students {
			fmt.Println(name, ":", marks)
		}
	}

	// Adding data to an existing nested map
	classes["ClassA"]["Vikas"] = 87

	fmt.Println("\nUpdated ClassA:", classes["ClassA"])
}
