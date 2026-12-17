package company

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("FullTime #%d (%s): salary=%.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("PartTime #%d (%s): rate=%.2f, hours=%.2f, pay=%.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, emp := range c.employees {
		fmt.Println(emp.GetDetails())
	}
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
	comp := NewCompany()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\nCompany")
		fmt.Println("1. Add full-time employee")
		fmt.Println("2. Add part-time employee")
		fmt.Println("3. List employees")
		fmt.Println("0. Back")

		choice := readLine(reader, "> ")
		switch choice {
		case "1":
			idStr := readLine(reader, "ID: ")
			id, err := strconv.ParseUint(idStr, 10, 64)
			if err != nil {
				fmt.Println("Error: invalid ID")
				continue
			}
			name := readLine(reader, "Name: ")
			salStr := readLine(reader, "Monthly salary: ")
			salary, err := strconv.ParseFloat(salStr, 64)
			if err != nil {
				fmt.Println("Error: invalid salary")
				continue
			}
			if err := comp.AddEmployee(id, FullTimeEmployee{ID: id, Name: name, MonthlySalary: salary}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "2":
			idStr := readLine(reader, "ID: ")
			id, err := strconv.ParseUint(idStr, 10, 64)
			if err != nil {
				fmt.Println("Error: invalid ID")
				continue
			}
			name := readLine(reader, "Name: ")
			rateStr := readLine(reader, "Hourly rate: ")
			rate, err := strconv.ParseFloat(rateStr, 64)
			if err != nil {
				fmt.Println("Error: invalid hourly rate")
				continue
			}
			hoursStr := readLine(reader, "Hours worked: ")
			hours, err := strconv.ParseFloat(hoursStr, 64)
			if err != nil {
				fmt.Println("Error: invalid hours worked")
				continue
			}
			if err := comp.AddEmployee(id, PartTimeEmployee{ID: id, Name: name, HourlyRate: rate, HoursWorked: hours}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}
		case "3":
			comp.ListEmployees()
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
