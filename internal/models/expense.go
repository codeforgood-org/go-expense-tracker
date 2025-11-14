package models

import (
	"fmt"
	"time"
)

// Expense represents a single expense entry
type Expense struct {
	ID          string    `json:"id"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Description string    `json:"description,omitempty"`
	Date        time.Time `json:"date"`
}

// String returns a formatted string representation of the expense
func (e Expense) String() string {
	desc := ""
	if e.Description != "" {
		desc = fmt.Sprintf(" - %s", e.Description)
	}
	return fmt.Sprintf("ID: %s | $%.2f | %s | %s%s",
		e.ID,
		e.Amount,
		e.Category,
		e.Date.Format("2006-01-02"),
		desc,
	)
}

// Validate checks if the expense data is valid
func (e Expense) Validate() error {
	if e.Amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if e.Category == "" {
		return fmt.Errorf("category cannot be empty")
	}
	if e.ID == "" {
		return fmt.Errorf("ID cannot be empty")
	}
	return nil
}
