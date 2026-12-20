/*
Program 3: Real-World Backend Payment System
Advanced
 Backend project


Topics covered:
1. Interfaces with multiple structs
2. Implicit implementation
3. Multiple interface methods
4. Interface composition
5. Pointer receivers
6. Interface parameters
7. Returning interfaces
8. Polymorphism
9. Dependency injection
10. Type assertion
11. Type switch
12. Empty interface
13. Error handling with interfaces

*/

package main

import (
	"errors"
	"fmt"
)

type Payment interface {
	Pay(amount float64) error
	Refund(amount float64) error
}
type UPI struct {
	Balance float64
}

type Card struct {
	Balance float64
}

func (u *UPI) Pay(amount float64) error {
	if amount <= 0 {
		return errors.New("invalid payment amount")
	}

	u.Balance -= amount
	fmt.Println("UPI payment successful:", amount)

	return nil
}

func (u *UPI) Refund(amount float64) error {
	u.Balance += amount
	fmt.Println("UPI refund successful:", amount)

	return nil
}

func (c *Card) Pay(amount float64) error {
	if amount <= 0 {
		return errors.New("invalid payment amount")
	}

	c.Balance -= amount
	fmt.Println("Card payment successful:", amount)

	return nil
}

func (c *Card) Refund(amount float64) error {
	c.Balance += amount
	fmt.Println("Card refund successful:", amount)

	return nil
}

// 5. Interface as function parameter
func ProcessPayment(p Payment, amount float64) error {
	return p.Pay(amount)
}

// 6. Returning an interface
func CreatePayment(method string) Payment {
	switch method {
	case "upi":
		return &UPI{Balance: 5000}
	case "card":
		return &Card{Balance: 10000}
	default:
		return nil
	}
}

// 7. Interface composition
type PaymentLogger interface {
	Log(message string)
}

type PaymentService interface {
	Payment
	PaymentLogger
}

type Logger struct{}

func (l Logger) Log(message string) {
	fmt.Println("LOG:", message)
}

// 8. Dependency injection
func ExecutePayment(service PaymentService, amount float64) error {
	service.Log("Processing payment")

	if err := service.Pay(amount); err != nil {
		service.Log("Payment failed: " + err.Error())
		return err
	}

	service.Log("Payment completed")
	return nil
}

// 9. Type assertion
func CheckPayment(p Payment) {
	if upi, ok := p.(*UPI); ok {
		fmt.Println("UPI balance:", upi.Balance)
	}
}

// 10. Empty interface and type switch
func ShowDetails(value any) {
	switch v := value.(type) {
	case string:
		fmt.Println("String:", v)
	case float64:
		fmt.Println("Amount:", v)
	default:
		fmt.Printf("Type: %T\n", v)
	}
}

func main() {

	// Create payment
	upi := &UPI{Balance: 5000}

	// Dependency injection
	service := struct {
		Payment
		PaymentLogger
	}{
		Payment:       upi,
		PaymentLogger: Logger{},
	}

	// Process payment
	err := ExecutePayment(service, 1000)

	if err != nil {
		fmt.Println("Error:", err)
	}

	// Refund
	err = upi.Refund(500)

	if err != nil {
		fmt.Println("Error:", err)
	}

	// Type assertion
	CheckPayment(upi)

	// Returning interface
	card := CreatePayment("card")

	if card != nil {
		ProcessPayment(card, 2000)
	}

	// Empty interface
	ShowDetails("Golang Backend")
	ShowDetails(1500.50)
}
