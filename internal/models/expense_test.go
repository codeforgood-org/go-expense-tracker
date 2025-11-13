package models

import (
	"strings"
	"testing"
	"time"
)

func TestExpenseValidate(t *testing.T) {
	tests := []struct {
		name    string
		expense Expense
		wantErr bool
	}{
		{
			name: "valid expense",
			expense: Expense{
				ID:       "test123",
				Amount:   50.00,
				Category: "Food",
				Date:     time.Now(),
			},
			wantErr: false,
		},
		{
			name: "zero amount",
			expense: Expense{
				ID:       "test123",
				Amount:   0,
				Category: "Food",
				Date:     time.Now(),
			},
			wantErr: true,
		},
		{
			name: "negative amount",
			expense: Expense{
				ID:       "test123",
				Amount:   -10.00,
				Category: "Food",
				Date:     time.Now(),
			},
			wantErr: true,
		},
		{
			name: "empty category",
			expense: Expense{
				ID:     "test123",
				Amount: 50.00,
				Date:   time.Now(),
			},
			wantErr: true,
		},
		{
			name: "empty ID",
			expense: Expense{
				Amount:   50.00,
				Category: "Food",
				Date:     time.Now(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.expense.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestExpenseString(t *testing.T) {
	date := time.Date(2025, 11, 13, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		expense  Expense
		contains []string
	}{
		{
			name: "with description",
			expense: Expense{
				ID:          "abc123",
				Amount:      50.00,
				Category:    "Food",
				Description: "Lunch at restaurant",
				Date:        date,
			},
			contains: []string{"abc123", "$50.00", "Food", "2025-11-13", "Lunch at restaurant"},
		},
		{
			name: "without description",
			expense: Expense{
				ID:       "xyz789",
				Amount:   25.50,
				Category: "Transport",
				Date:     date,
			},
			contains: []string{"xyz789", "$25.50", "Transport", "2025-11-13"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.expense.String()
			for _, substr := range tt.contains {
				if !strings.Contains(result, substr) {
					t.Errorf("String() = %v, should contain %v", result, substr)
				}
			}
		})
	}
}
