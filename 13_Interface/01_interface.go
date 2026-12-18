/* Topics covered:

1. Declaring interfaces
2. Implementing interfaces
3. Implicit implementation
4. Multiple methods in interfaces
5. Interfaces with structs
6. Interface as function parameters
7. Returning interfaces from functions
8. Polymorphism

*/

package main

import "fmt"

// 1. Declare an interface
type Employee interface {
	Work()
	GetSalary() float64
}

// 2. Structs
type Developer struct {
	Name   string
	Salary float64
}

type Designer struct {
	Name   string
	Salary float64
}

// 3. Implement interface methods
func (d Developer) Work() {
	fmt.Println(d.Name, "is developing software")
}

func (d Developer) GetSalary() float64 {
	return d.Salary
}

func (d Designer) Work() {
	fmt.Println(d.Name, "is designing UI")
}

func (d Designer) GetSalary() float64 {
	return d.Salary
}

// 4. Interface as function parameter
func EmployeeDetails(e Employee) {
	e.Work()
	fmt.Println("Salary:", e.GetSalary())
}

// 5. Returning an interface
func CreateEmployee() Employee {
	return Developer{
		Name:   "Avinash",
		Salary: 50000,
	}
}

func main() {
	developer := Developer{"Avinash", 50000}
	designer := Designer{"Rahul", 40000}

	fmt.Println("Developer:")
	EmployeeDetails(developer)

	fmt.Println("\nDesigner:")
	EmployeeDetails(designer)

	fmt.Println("\nReturned Interface:")
	employee := CreateEmployee()
	EmployeeDetails(employee)
}
