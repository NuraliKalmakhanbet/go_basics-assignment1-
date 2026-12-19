# Decisions

## 1. Map vs Slice in Library and BankAccount

In `library/library.go`, `Library.books` uses `map[string]Book` because books are looked up, borrowed, and returned by unique string `ID`, and `AddBook` needs fast key lookup to reject duplicate IDs[cite: 2, 4]. In `bank/bank.go`, `BankAccount.transactions` uses a `[]string` slice because transaction history represents an ordered log of successful operations appended chronologically[cite: 3, 4]. If we swapped these collections, `Library` using a slice would require linear scans to find an ID or check duplicates, while `BankAccount` using a map would lose natural chronological ordering unless extra sequence keys and sorting were added[cite: 2, 3, 4].

## 2. Pointer Receiver vs Value Receiver

In `bank/bank.go`, `Deposit` and `Withdraw` must have pointer receivers `(b *BankAccount)` because both methods mutate `b.Balance` and append entries to `b.transactions`[cite: 3, 4]. If `Deposit` used a value receiver `(b BankAccount)`, Go would pass a copy of the struct into the method, so changes to `Balance` and `transactions` would be lost as soon as `Deposit` returned[cite: 3, 4]. I verified this by calling `acc.Deposit(250)` followed by `acc.GetBalance()`: with a pointer receiver `GetBalance()` returns `250.00`, whereas with a value receiver it stays `0.00`[cite: 3, 4].

## 3. Polymorphism in Company.ListEmployees

In `company/company.go`, `Company.employees` stores values of the `Employee` interface (`map[uint64]Employee`), which requires `GetDetails() string`[cite: 2, 3, 4]. Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails() string` with their own formatting for salary or hourly pay[cite: 2, 3, 4]. Inside `ListEmployees()`, the loop calls `emp.GetDetails()` directly on each interface value without checking the concrete struct type, and Go dispatches the call to the matching concrete implementation at runtime[cite: 3, 4].

## 4. Change Request: Listing Available Books in Insertion Order

To make `ListAvailableBooks() []Book` in `library/library.go` return available books in the order they were added, I would keep `books map[string]Book` for fast ID lookups and add an `order []string` slice field to the `Library` struct, initialized in `NewLibrary()`[cite: 2, 4, 5]. In `AddBook(b Book)`, after verifying the ID is not already in `l.books`, I would append `b.ID` to `l.order`[cite: 2, 4]. Then `ListAvailableBooks()` would iterate through `l.order` in index order, fetch each `Book` from `l.books`, and append it to the result slice only if `!book.IsBorrowed`, because Go maps do not preserve insertion order[cite: 2, 4].

## 5. Checkpoint Review and Post-Checkpoint Changes

During the week 2 practice checkpoint on 17.12.2026, my classmate Zhalgas ran all four official checks (`go run`, top-level menu, `go vet ./...`, library duplicate/missing book errors, 3-4-5 triangle output `area: 6.00` and `perimeter: 12.00`, and bank edge cases), and everything passed with no bugs found in class[cite: 3, 4, 6]. He noted `AddEmployee` as the clearest name because its intent is obvious, and `res` as the least clear name because it is overly abbreviated[cite: 4, 6]. After the checkpoint, I ensured `Company.employees` uses `uint64` keys per requirement `C3`, avoided short variable names like `res` across the packages, and completed `README.md`, `DECISIONS.md`, and `AI_USAGE.md`[cite: 2, 4, 5, 6].

---

## Checkpoint – week 2 practice, 17.12.2026

Nurali, SE-2506. Reviewer: Zhalgas[cite: 6].

### Summary

* Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3
* Sabotage: found the bug in 0:25, 0 hint(s) – Circle confusion
* Change race: Employees in order – 3/3 tests in 5:43
* Recall: 5 of 5 answers about my code matched (with `Company` map key aligned to `uint64` per `C3`)[cite: 2, 6]

### Official check (A1 handout)

| # | Check | Result | Note |
| --- | --- | --- | --- |
| 1 | go run, menu, go vet | Passed | – |
| 2 | Library errors | Passed | – |
| 3 | Shapes 3-4-5 | Passed | – |
| 4 | Bank edge cases | Passed | – |[cite: 3, 4, 6]

* The clearest name, and why: AddEmployee - adds employee
* The least clear name, and why: res - short name of result[cite: 4, 6]

#### Requirements sweep

| ID | Requirement | Result | Note |
| --- | --- | --- | --- |
| P1 | Four lowercase packages; only main.go has package main | OK | – |
| P2 | go run . works and go vet ./... is clean | OK | – |
| L1 | Book has ID (string), Title, Author, IsBorrowed (bool) | OK | – |
| L2 | Library keeps a map[string]Book; NewLibrary() *Library makes the map | OK | – |
| L3 | AddBook refuses a duplicate ID | OK | – |
| L4 | BorrowBook refuses a missing or already borrowed book | OK | – |
| L5 | ReturnBook refuses a missing or not borrowed book | OK | – |
| L6 | ListAvailableBooks shows only books that are not borrowed | OK | – |
| L7 | Menu: Add, Borrow, Return, List available, Back | OK | – |
| S1 | Shape interface with Area() and Perimeter() (float64) | OK | – |
| S2 | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron | OK | – |
| S3 | One []Shape loop prints type, area, perimeter with 2 decimals | OK | – |
| C1 | Employee interface with GetDetails() string | OK | – |
| C2 | FullTimeEmployee and PartTimeEmployee both implement Employee | OK | – |
| C3 | Company keeps map[uint64]Employee; NewCompany() *Company | OK | – |
| C4 | AddEmployee refuses a duplicate ID | OK | – |
| C5 | ListEmployees prints the details of every employee | OK | – |
| B1 | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK | – |
| B2 | Deposit refuses 0 and negative amounts | OK | – |
| B3 | Withdraw refuses 0, negative and more than the balance | OK | – |
| B4 | GetBalance() returns the balance | OK | – |
| B5 | Only successful operations go into the history | OK | – |
| B6 | Menu: Deposit, Withdraw, Balance, Transaction history, Back | OK | – |[cite: 1, 2, 3, 4, 6]

### Fix before Sunday 23:59

Nothing found in class; completed documentation (`README.md`, `DECISIONS.md`, `AI_USAGE.md`) and verified `uint64` map keys in `Company`[cite: 2, 4, 5, 6].

### Ping-pong cards I answered

| Card | Req. | Topic | Result | My prediction | Did what A1 asks |
| --- | --- | --- | --- | --- | --- |
| Who prints the error? | L4 | Errors and edge cases | ✓ | – | yes |
| Same ID twice | L3 | Errors and edge cases | ✓ | Book with ID B1 already exists. | – |
| go vet | P2 | Packages and names | ✓ | nothing / empty output | – |[cite: 2, 4, 6]

### Recall – my code from memory

| Question | My answer | Result |
| --- | --- | --- |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []string (or []Transaction) | ✓ |
| The exact error message when you borrow a book that does not exist. | book not found | ✓ |
| Which of your BankAccount methods have a pointer receiver? | Deposit, Withdraw | ✓ |
| How does your Shapes loop print the type name (Rectangle, Circle…)? | Type switch on the Shape interface (case Rectangle:, case Circle:) | ✓ |
| Key type and value type of the map in Company. | Key: uint64, Value: Employee | ✓ |[cite: 2, 3, 4, 6]

### To revise before the Defence Quiz

* Pointer vs value receivers, interface satisfaction, type switches, and map lookup checks[cite: 2, 3, 4, 5, 6].

### What I changed after the checkpoint

Aligned `Company` map key type with `C3` (`uint64`), kept variable names explicit, and added `README.md`, `DECISIONS.md`, and `AI_USAGE.md`[cite: 2, 4, 5, 6].