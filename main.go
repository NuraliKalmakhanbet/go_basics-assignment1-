package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/NuraliKalmahanbet/assignment1/bank"
	"github.com/NuraliKalmahanbet/assignment1/company"
	"github.com/NuraliKalmahanbet/assignment1/library"
	"github.com/NuraliKalmahanbet/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			return
		}
		choice := strings.TrimSpace(line)

		switch choice {
		case "1":
			library.RunMenu()
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunMenu()
		case "4":
			bank.RunMenu()
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
