package library

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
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
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nLibrary")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")

		choice := readLine(reader, "> ")
		switch choice {
		case "1":
			id := readLine(reader, "ID: ")
			title := readLine(reader, "Title: ")
			author := readLine(reader, "Author: ")
			if id == "" {
				fmt.Println("Error:", errors.New("book ID cannot be empty"))
				continue
			}
			err := lib.AddBook(Book{
				ID:         id,
				Title:      title,
				Author:     author,
				IsBorrowed: false,
			})
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			id := readLine(reader, "ID: ")
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			id := readLine(reader, "ID: ")
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				for _, b := range books {
					fmt.Printf("[%s] %s by %s\n", b.ID, b.Title, b.Author)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
