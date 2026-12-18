/*

Topics covered:
1. Empty interface (any)
2. Type assertion
3. Type switch
4. Interface composition
5. Interface embedding
6. Pointer receivers and interfaces
7. Nil interfaces
8. Interface with different data types

*/

package main

import "fmt"

// 1. Interface composition
type Reader interface {
	Read()
}

type Writer interface {
	Write()
}

// 2. Interface embedding
type FileManager interface {
	Reader
	Writer
}

// 3. Struct
type File struct {
	Name string
}

// 4. Pointer receiver
func (f *File) Read() {
	fmt.Println("Reading file:", f.Name)
}

func (f *File) Write() {
	fmt.Println("Writing file:", f.Name)
}

// 5. Empty interface / any
func ShowValue(value any) {
	fmt.Println("Value:", value)
}

// 6. Type assertion
func CheckString(value any) {
	str, ok := value.(string)

	if ok {
		fmt.Println("String value:", str)
	} else {
		fmt.Println("Not a string")
	}
}

// 7. Type switch
func CheckType(value any) {
	switch v := value.(type) {
	case int:
		fmt.Println("Integer:", v)
	case string:
		fmt.Println("String:", v)
	case bool:
		fmt.Println("Boolean:", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

// 8. Nil interface demonstration
type Speaker interface {
	Speak()
}

type Person struct{}

func (p *Person) Speak() {
	fmt.Println("Person is speaking")
}

func main() {

	// Interface embedding and pointer receiver
	var fm FileManager = &File{Name: "notes.txt"}

	fm.Read()
	fm.Write()

	// Empty interface
	ShowValue(100)
	ShowValue("Golang")
	ShowValue(true)

	// Type assertion
	CheckString("Hello Go")
	CheckString(100)

	// Type switch
	CheckType(50)
	CheckType("Developer")
	CheckType(false)

	// Typed nil inside an interface
	var person *Person = nil
	var speaker Speaker = person

	fmt.Println("Speaker interface is nil:", speaker == nil)

	// A genuinely nil interface
	var emptySpeaker Speaker
	fmt.Println("Empty interface is nil:", emptySpeaker == nil)
}
