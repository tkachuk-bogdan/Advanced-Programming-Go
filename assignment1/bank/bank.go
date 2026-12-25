package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(number, holder string, initial float64) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Balance:       initial,
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("DEPOSIT +%.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if a.Balance < amount {
		return errors.New("available balance can not be less then the withdraw amount")
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("WITHDRAW -%.2f", amount))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func RunMenu(reader *bufio.Reader) {
	acc := NewBankAccount("KZ001", "Bogdan Tkachuk", 0)
	for {
		fmt.Println("\nBank")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		switch readLine(reader, "> ") {
		case "1":
			val, err := strconv.ParseFloat(readLine(reader, "Amount: "), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Deposit(val); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposited.")
			}
		case "2":
			val, err := strconv.ParseFloat(readLine(reader, "Amount: "), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			if err := acc.Withdraw(val); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawn.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for _, tx := range acc.transactions {
				fmt.Println("-", tx)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}