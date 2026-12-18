package main

import "fmt"

// =====================================
// 1. CUSTOM TYPE
// =====================================

type AccountType string

const (
	Savings AccountType = "Savings"
	Current AccountType = "Current"
)

// =====================================
// 2. STRUCT
// =====================================

type BankAccount struct {
	Name        string
	AccountNo   int
	AccountType AccountType
	Balance     float64
}

// =====================================
// 3. INTERFACE
// =====================================

type AccountOperations interface {
	Display()
	Deposit(amount float64) bool
	Withdraw(amount float64) bool
	GetBalance() float64
}

// =====================================
// 4. DEFINING METHODS
// =====================================

// 5. VALUE RECEIVER
func (a BankAccount) Display() {
	fmt.Println("\n----- Account Details -----")
	fmt.Println("Name:", a.Name)
	fmt.Println("Account Number:", a.AccountNo)
	fmt.Println("Account Type:", a.AccountType)
	fmt.Println("Balance:", a.Balance)
}

// Value Receiver
func (a BankAccount) CheckAccount() {
	fmt.Println("Checking account for:", a.Name)
}

// =====================================
// 6. POINTER RECEIVER
// =====================================

func (a *BankAccount) UpdateName(name string) {
	a.Name = name
}

// =====================================
// 7. METHODS WITH PARAMETERS
// AND RETURN VALUES
// =====================================

func (a *BankAccount) Deposit(amount float64) bool {

	if amount <= 0 {
		fmt.Println("Invalid deposit amount")
		return false
	}

	a.Balance += amount
	fmt.Println("Deposited:", amount)

	return true
}

func (a *BankAccount) Withdraw(amount float64) bool {

	if amount <= 0 {
		fmt.Println("Invalid withdrawal amount")
		return false
	}

	if amount > a.Balance {
		fmt.Println("Insufficient balance")
		return false
	}

	a.Balance -= amount
	fmt.Println("Withdrawn:", amount)

	return true
}

// Method with Return Value
func (a BankAccount) GetBalance() float64 {
	return a.Balance
}

// =====================================
// 8. METHODS ON CUSTOM TYPES
// =====================================

func (t AccountType) IsValid() bool {
	return t == Savings || t == Current
}

// =====================================
// 9. METHOD SETS
// =====================================

func showMethodSets() {

	fmt.Println("\n----- Method Sets -----")

	account := BankAccount{
		Name:    "Rahul",
		Balance: 5000,
	}

	// Value receiver
	account.Display()

	// Pointer receiver
	account.Deposit(1000)

	// Explicit pointer
	ptr := &account
	ptr.Withdraw(500)

	fmt.Println("Final Balance:", ptr.GetBalance())
}

func main() {

	// Creating Account
	account := BankAccount{
		Name:        "Avinash",
		AccountNo:   101,
		AccountType: Savings,
		Balance:     5000,
	}

	// 1. Custom Type Method
	fmt.Println("Valid Account Type:", account.AccountType.IsValid())

	// 2. Value Receiver
	fmt.Println("\n----- Value Receiver -----")
	account.Display()
	account.CheckAccount()

	// 3. Pointer Receiver
	fmt.Println("\n----- Pointer Receiver -----")
	account.UpdateName("Avinash Kumar")
	fmt.Println("Updated Name:", account.Name)

	// 4. Interface Implementation
	fmt.Println("\n----- Interface Methods -----")

	var operations AccountOperations = &account

	operations.Display()

	// 5. Deposit
	fmt.Println("\n----- Deposit Operation -----")
	operations.Deposit(2000)

	// 6. Withdraw
	fmt.Println("\n----- Withdraw Operation -----")
	operations.Withdraw(1000)

	// 7. Return Value
	fmt.Println("\n----- Get Balance -----")
	fmt.Println("Current Balance:", operations.GetBalance())

	// 8. Method Sets
	showMethodSets()

	// Final Account Details
	fmt.Println("\n----- Final Account -----")
	account.Display()

	fmt.Println("\nBank Management Program Completed!")
}
