# Personal Expense Tracker CLI

A production-grade command-line expense tracker built with Go to demonstrate core programming concepts from "The Go Programming Language" Chapter 2.

## 📚 Learning Objectives

This project teaches you:
- **Names**: Go naming conventions and visibility rules
- **Declarations**: Variable, constant, type, and function declarations
- **Variables**: Different declaration styles and when to use them
- **Assignments**: Simple, compound, and tuple assignments
- **Type Declarations**: Creating custom types for type safety
- **Packages and Files**: Organizing Go code
- **Scope**: Understanding variable visibility and lifetime

## ✨ Features

- ✅ Add expenses with amount, category, and description
- 📋 List all recorded expenses
- 📊 View summary with totals by category
- 💾 Automatic data persistence to file
- 🔄 Load previous expenses on startup
- 🎯 Five predefined categories (Food, Transport, Entertainment, Utilities, Other)

## 🚀 Quick Start

### Prerequisites

- Go 1.16 or higher installed ([Download Go](https://golang.org/dl/))

### Installation

```bash
# Clone or create the project directory
mkdir expense-tracker
cd expense-tracker

# Create main.go with the provided code

# Run directly
go run main.go

# Or build an executable
go build -o expense-tracker
./expense-tracker
```

## 📖 Usage

### Commands

| Command | Description |
|---------|-------------|
| `add` | Add a new expense interactively |
| `list` | Display all recorded expenses |
| `summary` | Show expense totals by category |
| `save` | Save expenses to file |
| `quit` | Save and exit the program |

### Example Session

```
=== Personal Expense Tracker ===
Commands: add, list, summary, save, quit

Enter command: add
Enter amount: $45.50
Select category:
1. Food
2. Transport
3. Entertainment
4. Utilities
5. Other
Enter category number: 1
Enter description: Grocery shopping

✓ Expense added successfully! (ID: 1)

Enter command: list

=== All Expenses ===
1. [Food] $45.50 - Grocery shopping (2024-11-12)

Enter command: summary

=== Expense Summary ===
Food: $45.50 (100.0%)

Grand Total: $45.50

Enter command: quit
✓ Expenses saved to expenses.txt
Goodbye!
```

## 🏗️ Project Structure

```
expense-tracker/
├── main.go           # Main application code
├── expenses.txt      # Auto-generated data file
└── README.md         # This file
```

## 🔍 Code Concepts Explained

### Names (2.1)
```go
// Exported (visible outside package) - starts with uppercase
type Expense struct { ... }

// Unexported (package-private) - starts with lowercase
var expenses []Expense
```

### Declarations (2.2)
```go
const CategoryFood ExpenseCategory = "Food"  // Constant
var expenses []Expense                       // Variable
type ExpenseCategory string                  // Type
func addExpense(scanner *bufio.Scanner)      // Function
```

### Variables (2.3)
```go
// Package-level variable
var expenses []Expense

// Local variable with type
var amount float64

// Short declaration (function-level only)
scanner := bufio.NewScanner(os.Stdin)
```

### Assignments (2.4)
```go
amount = 45.50                    // Simple assignment
nextID++                          // Increment
categoryTotals[cat] += exp.Amount // Compound assignment
amount, err := parseFloat()       // Tuple assignment
```

### Type Declarations (2.5)
```go
// String-based type for type safety
type ExpenseCategory string

// Struct type for complex data
type Expense struct {
    ID          int
    Amount      float64
    Category    ExpenseCategory
    Description string
    Date        time.Time
}
```

### Scope (2.7)
```go
var nextID = 1  // Package scope

func main() {
    running := true  // Function scope
    
    for running {
        cmd := input()  // Block scope
    }
}
```

## 🎯 Practice Exercises

### Beginner
1. Add a new expense category (e.g., "Healthcare")
2. Change the data file name to use your name
3. Add colors to the terminal output

### Intermediate
4. Implement a `delete` command to remove expenses by ID
5. Add a `search` command to filter by description
6. Calculate and display average expense per category

### Advanced
7. Filter expenses by date range
8. Export data to CSV format
9. Add budget limits per category with warnings
10. Split code into multiple files (main.go, expense.go, storage.go)

## 📦 Data Storage

Expenses are stored in `expenses.txt` using pipe-delimited format:
```
1|45.50|Food|Grocery shopping|2024-11-12T10:30:00Z
2|15.00|Transport|Bus fare|2024-11-12T14:20:00Z
```

The file is automatically:
- Created on first save
- Loaded on program startup
- Updated when you quit or use the `save` command

## 🛠️ Production Features

- ✅ **Error Handling**: All operations check and handle errors
- ✅ **Data Validation**: Input is validated before processing
- ✅ **Resource Management**: Files are properly closed using `defer`
- ✅ **Persistence**: Data survives program restarts
- ✅ **Type Safety**: Custom types prevent category typos
- ✅ **Clean Code**: Single-responsibility functions

## 🐛 Troubleshooting

**Q: Program won't start**
- Make sure Go is installed: `go version`
- Check you're in the correct directory

**Q: Can't save expenses**
- Ensure you have write permissions in the directory
- Check disk space

**Q: Invalid input errors**
- Enter numbers without currency symbols for amounts
- Use only the category numbers (1-5)
