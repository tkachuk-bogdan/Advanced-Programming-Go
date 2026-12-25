package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/tkachuk-bogdan/Advanced-Programming-Go/assignment1/bank"
	"github.com/tkachuk-bogdan/Advanced-Programming-Go/assignment1/company"
	"github.com/tkachuk-bogdan/Advanced-Programming-Go/assignment1/library"
	"github.com/tkachuk-bogdan/Advanced-Programming-Go/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")
		choice, _ := reader.ReadString('\n')
		switch strings.TrimSpace(choice) {
		case "1":
			library.RunMenu(reader)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(reader)
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
