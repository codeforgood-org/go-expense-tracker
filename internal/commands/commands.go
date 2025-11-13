package commands

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/codeforgood-org/go-expense-tracker/internal/models"
	"github.com/codeforgood-org/go-expense-tracker/internal/storage"
	"github.com/codeforgood-org/go-expense-tracker/pkg/utils"
)

// Commander handles all CLI commands
type Commander struct {
	storage *storage.Storage
}

// New creates a new Commander instance
func New(storage *storage.Storage) *Commander {
	return &Commander{
		storage: storage,
	}
}

// Add adds a new expense
func (c *Commander) Add(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: add <amount> <category> [description]")
	}

	amount, err := strconv.ParseFloat(args[0], 64)
	if err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}

	category := args[1]
	description := ""
	if len(args) > 2 {
		description = strings.Join(args[2:], " ")
	}

	expense := models.Expense{
		ID:          utils.GenerateID(),
		Amount:      amount,
		Category:    category,
		Description: description,
		Date:        time.Now(),
	}

	if err := c.storage.Add(expense); err != nil {
		return fmt.Errorf("failed to add expense: %w", err)
	}

	fmt.Printf("✓ Expense added successfully (ID: %s)\n", expense.ID)
	return nil
}

// List displays all expenses
func (c *Commander) List(args []string) error {
	expenses, err := c.storage.Load()
	if err != nil {
		return fmt.Errorf("failed to load expenses: %w", err)
	}

	if len(expenses) == 0 {
		fmt.Println("No expenses recorded.")
		return nil
	}

	// Sort by date (newest first)
	sort.Slice(expenses, func(i, j int) bool {
		return expenses[i].Date.After(expenses[j].Date)
	})

	var total float64
	fmt.Println("\n📊 All Expenses:")
	fmt.Println(strings.Repeat("-", 80))
	for _, e := range expenses {
		fmt.Println(e.String())
		total += e.Amount
	}
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Total: $%.2f\n\n", total)

	return nil
}

// Delete removes an expense by ID
func (c *Commander) Delete(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: delete <id>")
	}

	id := args[0]
	if err := c.storage.Delete(id); err != nil {
		return fmt.Errorf("failed to delete expense: %w", err)
	}

	fmt.Printf("✓ Expense %s deleted successfully\n", id)
	return nil
}

// Summary displays expense summary by category
func (c *Commander) Summary(args []string) error {
	summary, err := c.storage.GetSummaryByCategory()
	if err != nil {
		return fmt.Errorf("failed to get summary: %w", err)
	}

	if len(summary) == 0 {
		fmt.Println("No expenses recorded.")
		return nil
	}

	// Sort categories by total amount (descending)
	type categoryTotal struct {
		category string
		total    float64
	}
	categories := make([]categoryTotal, 0, len(summary))
	var grandTotal float64

	for cat, total := range summary {
		categories = append(categories, categoryTotal{cat, total})
		grandTotal += total
	}

	sort.Slice(categories, func(i, j int) bool {
		return categories[i].total > categories[j].total
	})

	fmt.Println("\n💰 Expense Summary by Category:")
	fmt.Println(strings.Repeat("-", 60))
	for _, ct := range categories {
		percentage := (ct.total / grandTotal) * 100
		fmt.Printf("%-20s $%10.2f (%5.1f%%)\n", ct.category, ct.total, percentage)
	}
	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("%-20s $%10.2f\n\n", "TOTAL", grandTotal)

	return nil
}

// Categories lists all unique categories
func (c *Commander) Categories(args []string) error {
	categories, err := c.storage.GetCategories()
	if err != nil {
		return fmt.Errorf("failed to get categories: %w", err)
	}

	if len(categories) == 0 {
		fmt.Println("No categories found.")
		return nil
	}

	fmt.Println("\n📋 Categories:")
	for _, cat := range categories {
		fmt.Printf("  • %s\n", cat)
	}
	fmt.Println()

	return nil
}

// Filter filters expenses by category
func (c *Commander) Filter(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: filter <category>")
	}

	category := args[0]
	expenses, err := c.storage.GetByCategory(category)
	if err != nil {
		return fmt.Errorf("failed to filter expenses: %w", err)
	}

	if len(expenses) == 0 {
		fmt.Printf("No expenses found for category: %s\n", category)
		return nil
	}

	// Sort by date (newest first)
	sort.Slice(expenses, func(i, j int) bool {
		return expenses[i].Date.After(expenses[j].Date)
	})

	var total float64
	fmt.Printf("\n📊 Expenses in category '%s':\n", category)
	fmt.Println(strings.Repeat("-", 80))
	for _, e := range expenses {
		fmt.Println(e.String())
		total += e.Amount
	}
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Total: $%.2f\n\n", total)

	return nil
}

// Range filters expenses by date range
func (c *Commander) Range(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: range <start-date> <end-date> (format: YYYY-MM-DD)")
	}

	start, err := time.Parse("2006-01-02", args[0])
	if err != nil {
		return fmt.Errorf("invalid start date (use YYYY-MM-DD): %w", err)
	}

	end, err := time.Parse("2006-01-02", args[1])
	if err != nil {
		return fmt.Errorf("invalid end date (use YYYY-MM-DD): %w", err)
	}

	// Set end date to end of day
	end = end.Add(24*time.Hour - time.Second)

	expenses, err := c.storage.GetByDateRange(start, end)
	if err != nil {
		return fmt.Errorf("failed to get expenses: %w", err)
	}

	if len(expenses) == 0 {
		fmt.Printf("No expenses found between %s and %s\n", args[0], args[1])
		return nil
	}

	// Sort by date (newest first)
	sort.Slice(expenses, func(i, j int) bool {
		return expenses[i].Date.After(expenses[j].Date)
	})

	var total float64
	fmt.Printf("\n📊 Expenses from %s to %s:\n", args[0], args[1])
	fmt.Println(strings.Repeat("-", 80))
	for _, e := range expenses {
		fmt.Println(e.String())
		total += e.Amount
	}
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Total: $%.2f\n\n", total)

	return nil
}

// Export exports expenses to CSV file
func (c *Commander) Export(args []string) error {
	filename := "expenses_export.csv"
	if len(args) > 0 {
		filename = args[0]
		if !strings.HasSuffix(filename, ".csv") {
			filename += ".csv"
		}
	}

	expenses, err := c.storage.Load()
	if err != nil {
		return fmt.Errorf("failed to load expenses: %w", err)
	}

	if len(expenses) == 0 {
		return fmt.Errorf("no expenses to export")
	}

	// Sort by date (oldest first for export)
	sort.Slice(expenses, func(i, j int) bool {
		return expenses[i].Date.Before(expenses[j].Date)
	})

	// Create CSV file
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"ID", "Date", "Amount", "Category", "Description"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write expenses
	for _, e := range expenses {
		record := []string{
			e.ID,
			e.Date.Format("2006-01-02 15:04:05"),
			fmt.Sprintf("%.2f", e.Amount),
			e.Category,
			e.Description,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	fmt.Printf("✓ Exported %d expenses to %s\n", len(expenses), filename)
	return nil
}

// PrintHelp displays help information
func (c *Commander) PrintHelp() {
	help := `
📱 Go Expense Tracker - Personal expense management tool

USAGE:
  expense-tracker <command> [arguments]

COMMANDS:
  add <amount> <category> [description]  Add a new expense
  list                                    List all expenses
  delete <id>                             Delete an expense by ID
  summary                                 Show expense summary by category
  categories                              List all categories
  filter <category>                       Filter expenses by category
  range <start-date> <end-date>           Filter by date range (YYYY-MM-DD)
  export [filename]                       Export expenses to CSV file
  help                                    Show this help message
  version                                 Show version information

EXAMPLES:
  expense-tracker add 50.00 groceries "Weekly shopping"
  expense-tracker add 25.50 transport "Taxi to airport"
  expense-tracker list
  expense-tracker delete abc123
  expense-tracker summary
  expense-tracker filter groceries
  expense-tracker range 2025-01-01 2025-01-31
  expense-tracker export expenses.csv

For more information, visit: https://github.com/codeforgood-org/go-expense-tracker
`
	fmt.Println(help)
}
