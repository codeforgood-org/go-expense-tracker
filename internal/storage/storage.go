package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/codeforgood-org/go-expense-tracker/internal/models"
)

// Storage handles persistence of expenses
type Storage struct {
	filePath string
	mu       sync.RWMutex
}

// New creates a new Storage instance
func New(filePath string) *Storage {
	return &Storage{
		filePath: filePath,
	}
}

// Load reads all expenses from the storage file
func (s *Storage) Load() ([]models.Expense, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Expense{}, nil
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var expenses []models.Expense
	if err := json.Unmarshal(data, &expenses); err != nil {
		return nil, fmt.Errorf("failed to parse expenses: %w", err)
	}

	return expenses, nil
}

// Save writes all expenses to the storage file
func (s *Storage) Save(expenses []models.Expense) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal expenses: %w", err)
	}

	if err := os.WriteFile(s.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// Add adds a new expense to storage
func (s *Storage) Add(expense models.Expense) error {
	if err := expense.Validate(); err != nil {
		return err
	}

	expenses, err := s.Load()
	if err != nil {
		return err
	}

	expenses = append(expenses, expense)
	return s.Save(expenses)
}

// Delete removes an expense by ID
func (s *Storage) Delete(id string) error {
	expenses, err := s.Load()
	if err != nil {
		return err
	}

	found := false
	filtered := make([]models.Expense, 0, len(expenses))
	for _, e := range expenses {
		if e.ID != id {
			filtered = append(filtered, e)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("expense with ID %s not found", id)
	}

	return s.Save(filtered)
}

// GetByCategory returns all expenses for a given category
func (s *Storage) GetByCategory(category string) ([]models.Expense, error) {
	expenses, err := s.Load()
	if err != nil {
		return nil, err
	}

	filtered := make([]models.Expense, 0)
	for _, e := range expenses {
		if e.Category == category {
			filtered = append(filtered, e)
		}
	}

	return filtered, nil
}

// GetByDateRange returns expenses within a date range
func (s *Storage) GetByDateRange(start, end time.Time) ([]models.Expense, error) {
	expenses, err := s.Load()
	if err != nil {
		return nil, err
	}

	filtered := make([]models.Expense, 0)
	for _, e := range expenses {
		if (e.Date.Equal(start) || e.Date.After(start)) &&
			(e.Date.Equal(end) || e.Date.Before(end)) {
			filtered = append(filtered, e)
		}
	}

	return filtered, nil
}

// GetSummaryByCategory returns total expenses grouped by category
func (s *Storage) GetSummaryByCategory() (map[string]float64, error) {
	expenses, err := s.Load()
	if err != nil {
		return nil, err
	}

	summary := make(map[string]float64)
	for _, e := range expenses {
		summary[e.Category] += e.Amount
	}

	return summary, nil
}

// GetCategories returns all unique categories
func (s *Storage) GetCategories() ([]string, error) {
	expenses, err := s.Load()
	if err != nil {
		return nil, err
	}

	categoryMap := make(map[string]bool)
	for _, e := range expenses {
		categoryMap[e.Category] = true
	}

	categories := make([]string, 0, len(categoryMap))
	for cat := range categoryMap {
		categories = append(categories, cat)
	}

	sort.Strings(categories)
	return categories, nil
}
