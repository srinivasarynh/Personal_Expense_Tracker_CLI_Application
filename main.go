package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type ExpenseCategory string

const (
	CategoryFood          ExpenseCategory = "Food"
	CategoryTransport     ExpenseCategory = "Transport"
	CategoryEntertainment ExpenseCategory = "Entertainment"
	CategoryUtilities     ExpenseCategory = "Utilities"
	CategoryOther         ExpenseCategory = "Other"
)

type Expense struct {
	ID          int
	Amount      float64
	Category    ExpenseCategory
	Description string
	Date        time.Time
}

var (
	expenses   []Expense
	nextID     = 1
	dataFile   = "expenses.txt"
	categories = []ExpenseCategory{
		CategoryFood,
		CategoryTransport,
		CategoryEntertainment,
		CategoryUtilities,
		CategoryOther,
	}
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	loadExpenses()

	fmt.Println("=== Personal Expense Tracker ===")
	fmt.Println("Commands: add, list, summary, save, quit")

	running := true
	for running {
		fmt.Print("\nEnter command: ")
		scanner.Scan()
		command := strings.TrimSpace(scanner.Text())

		switch command {
		case "add":
			addExpense(scanner)
		case "list":
			listExpenses()
		case "summary":
			showSummary()
		case "save":
			saveExpenses()
		case "quit":
			saveExpenses()
			running = false
			fmt.Println("Goodbye!")
		default:
			fmt.Println("unknown command. try: add, list, summary, save, quit")
		}
	}
}

func addExpense(scanner *bufio.Scanner) {
	var amount float64
	var category ExpenseCategory
	var description string

	fmt.Print("Enter amount: $")
	scanner.Scan()

	amountInput := scanner.Text()
	parsedAmount, err := strconv.ParseFloat(amountInput, 64)
	if err != nil {
		fmt.Println("invalid amount. Please enter a number")
		return
	}

	amount = parsedAmount

	fmt.Println("\nSelect Category:")
	for i, cat := range categories {
		fmt.Printf("%d. %s\n", i+1, cat)
	}
	fmt.Print("Enter category number:")
	scanner.Scan()
	categoryNum, err := strconv.Atoi(scanner.Text())
	if err != nil || categoryNum < 1 || categoryNum > len(categories) {
		fmt.Println("Invalid category selection")
		return
	}

	category = categories[categoryNum-1]

	fmt.Println("Enter description: ")
	scanner.Scan()
	description = scanner.Text()

	expense := Expense{
		ID:          nextID,
		Amount:      amount,
		Category:    category,
		Description: description,
		Date:        time.Now(),
	}
	expenses = append(expenses, expense)
	nextID++

	fmt.Printf("\n Expense added successfully! (ID: %d)\n", expense.ID)
}

func listExpenses() {
	if len(expenses) == 0 {
		fmt.Println("No expenses recorded yet.")
		return
	}

	fmt.Println("\n=== All Expenses ===")
	for i, exp := range expenses {
		fmt.Printf("%d. [%s] $%.2f - %s (%s)\n",
			i+1,
			exp.Category,
			exp.Amount,
			exp.Description,
			exp.Date.Format("2006-01-02"),
		)
	}
}

func showSummary() {
	if len(expenses) == 0 {
		fmt.Println("No expenses to summarize.")
		return
	}

	categoryTotals := make(map[ExpenseCategory]float64)

	var grantTotal float64
	for _, exp := range expenses {
		categoryTotals[exp.Category] += exp.Amount
		grantTotal += exp.Amount
	}

	fmt.Println("\n=== Expense Summary ===")
	for _, cat := range categories {
		if total, exists := categoryTotals[cat]; exists {
			percentage := (total / grantTotal) * 100
			fmt.Printf("%s: $%.2f (%.1f%%)\n", cat, total, percentage)
		}
	}

	fmt.Printf("\nGrand Total: $%.2f\n", grantTotal)
}

func saveExpenses() {
	file, err := os.Create(dataFile)
	if err != nil {
		fmt.Printf("Error saving expenses: %v\n", err)
		return
	}

	defer file.Close()

	for _, exp := range expenses {
		line := fmt.Sprintf("%d|%.2f|%s|%s|5s\n",
			exp.ID,
			exp.Amount,
			exp.Category,
			exp.Description,
			exp.Date.Format(time.RFC3339),
		)
		file.WriteString(line)
	}
	fmt.Printf("Expenses saved to %s\n", dataFile)
}

func loadExpenses() {
	file, err := os.Open(dataFile)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "|")
		if len(parts) != 5 {
			continue
		}

		id, _ := strconv.Atoi(parts[0])
		amount, _ := strconv.ParseFloat(parts[1], 64)
		category := ExpenseCategory(parts[2])
		description := parts[3]
		date, _ := time.Parse(time.RFC3339, parts[4])

		expense := Expense{
			ID:          id,
			Amount:      amount,
			Category:    category,
			Description: description,
			Date:        date,
		}

		expenses = append(expenses, expense)

		if id >= nextID {
			nextID = id + 1
		}
	}

	if len(expenses) > 0 {
		fmt.Printf("loaded %d existing expense(s)\n", len(expenses))
	}
}
