# Assignment 1 – Go Basics

One Go module organized into four lowercase packages (`library`, `shapes`, `company`, `bank`) with a single `main.go` entry point providing a top-level console menu.

## Project Structure

```text
assignment1/
├── go.mod
├── main.go
├── library/
│   └── library.go
├── shapes/
│   └── shapes.go
├── company/
│   └── company.go
├── bank/
│   └── bank.go
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## How to Run

From inside the `assignment1` folder:

```bash
go run .
```

To verify formatting and static checks:

```bash
gofmt -w .
go vet ./...
```

## Sample Sessions

### 1. Library (`library`)

```text
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 1

Library
1. Add book
2. Borrow
3. Return
4. List available
0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 4
[B1] The Go Programming Language by Donovan
> 2
ID: B1
Book borrowed.
> 3
ID: B1
Book returned.
> 0
```

### 2. Shapes (`shapes`)

```text
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 2
Rectangle
area: 12.00
perimeter: 14.00

Circle
area: 3.14
perimeter: 6.28

Square
area: 4.00
perimeter: 8.00

Triangle
area: 6.00
perimeter: 12.00
```

### 3. Company (`company`)

```text
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 3

Company
1. Add full-time employee
2. Add part-time employee
3. List employees
0. Back
> 1
ID: 101
Name: Aidar
Monthly salary: 500000
Employee added.
> 2
ID: 102
Name: Dana
Hourly rate: 3500
Hours worked: 40
Employee added.
> 3
FullTime #101 (Aidar): salary=500000.00
PartTime #102 (Dana): rate=3500.00, hours=40.00, pay=140000.00
> 0
```

### 4. Bank (`bank`)

```text
1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
> 4

Bank
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
> 1
Amount: 0
Error: amount must be greater than 0
> 1
Amount: 250
Deposited.
> 2
Amount: 500
Error: insufficient funds
> 2
Amount: 100
Withdrawn.
> 3
Balance: 150.00
> 4
Deposit: +250.00 (Balance: 250.00)
Withdraw: -100.00 (Balance: 150.00)
> 0
```