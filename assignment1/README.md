# Assignment 1 - Go Basics

Module: github.com/tkachuk-bogdan/Advanced-Programming-Go/assignment1

## Structure
- main.go - top-level menu (1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit)
- library/library.go - Book, Library, error handling, console menu
- shapes/shapes.go - Shape interface, Rectangle, Circle, Square, Triangle (Heron's formula)
- company/company.go - Employee interface, FullTimeEmployee, PartTimeEmployee, Company
- bank/bank.go - BankAccount, Deposit, Withdraw, GetBalance, transaction log, console menu

## How to run
cd assignment1
gofmt -w .
go vet ./...
go run .

## Sample sessions
Library:
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Test
Author: Test
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found

Shapes:
shapes.Rectangle: area 12.00, perimeter 14.00
shapes.Circle: area 3.14, perimeter 6.28
shapes.Square: area 4.00, perimeter 8.00
shapes.Triangle: area 6.00, perimeter 12.00

Company:
- FullTime #1 Amina (salary: 2500.00)
- PartTime #2 Daniyar (rate: 20.00, hours: 60.0)

Bank:
> 1
Amount: 0
Error: amount must be greater than 0
> 1
Amount: 1000
Deposited.
> 2
Amount: 1500
Error: insufficient funds
> 2
Amount: 250
Withdrawn.
> 3
Balance: 750.00
> 4
- DEPOSIT +1000.00
- WITHDRAW -250.00