package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(accountNumber, holderName string, initialBalance float64) *BankAccount {
	if initialBalance < 0 {
		initialBalance = 0
	}
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       initialBalance,
		transactions:  make([]string, 0),
	}
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	b.Balance += amount
	b.transactions = append(b.transactions, fmt.Sprintf("Deposit: +%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if amount > b.Balance {
		return errors.New("insufficient funds")
	}
	b.Balance -= amount
	b.transactions = append(b.transactions, fmt.Sprintf("Withdraw: -%.2f (Balance: %.2f)", amount, b.Balance))
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func (b *BankAccount) Transactions() []string {
	out := make([]string, len(b.transactions))
	copy(out, b.transactions)
	return out
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return ""
	}
	return strings.TrimSpace(line)
}

func RunMenu() {
	acc := NewBankAccount("ACC-001", "Nurali Kalmakhanbet", 0)
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nBank")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		choice := readLine(reader, "> ")
		switch choice {
		case "1":
			amtStr := readLine(reader, "Amount: ")
			amt, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if err := acc.Deposit(amt); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposited.")
			}
		case "2":
			amtStr := readLine(reader, "Amount: ")
			amt, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if err := acc.Withdraw(amt); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawn.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			history := acc.Transactions()
			if len(history) == 0 {
				fmt.Println("No transactions yet.")
			} else {
				for _, tx := range history {
					fmt.Println(tx)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
