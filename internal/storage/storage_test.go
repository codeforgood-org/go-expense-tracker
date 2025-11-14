package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/codeforgood-org/go-expense-tracker/internal/models"
)

func TestStorage_LoadAndSave(t *testing.T) {
	// Create temp file for testing
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_expenses.json")

	store := New(testFile)

	// Test loading from non-existent file
	expenses, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(expenses) != 0 {
		t.Errorf("Load() returned %d expenses, want 0", len(expenses))
	}

	// Test saving expenses
	testExpenses := []models.Expense{
		{
			ID:       "test1",
			Amount:   50.00,
			Category: "Food",
			Date:     time.Now(),
		},
		{
			ID:       "test2",
			Amount:   25.00,
			Category: "Transport",
			Date:     time.Now(),
		},
	}

	err = store.Save(testExpenses)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Test loading saved expenses
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(loaded) != len(testExpenses) {
		t.Errorf("Load() returned %d expenses, want %d", len(loaded), len(testExpenses))
	}
}

func TestStorage_Add(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_expenses.json")
	store := New(testFile)

	expense := models.Expense{
		ID:       "test123",
		Amount:   100.00,
		Category: "Shopping",
		Date:     time.Now(),
	}

	err := store.Add(expense)
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	expenses, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(expenses) != 1 {
		t.Errorf("Load() returned %d expenses, want 1", len(expenses))
	}

	if expenses[0].ID != expense.ID {
		t.Errorf("Load() expense ID = %v, want %v", expenses[0].ID, expense.ID)
	}
}

func TestStorage_Delete(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_expenses.json")
	store := New(testFile)

	// Add test expenses
	expenses := []models.Expense{
		{ID: "test1", Amount: 50.00, Category: "Food", Date: time.Now()},
		{ID: "test2", Amount: 25.00, Category: "Transport", Date: time.Now()},
		{ID: "test3", Amount: 100.00, Category: "Shopping", Date: time.Now()},
	}

	for _, exp := range expenses {
		if err := store.Add(exp); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}

	// Delete one expense
	err := store.Delete("test2")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deletion
	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(loaded) != 2 {
		t.Errorf("Load() returned %d expenses after delete, want 2", len(loaded))
	}

	// Verify test2 is gone
	for _, exp := range loaded {
		if exp.ID == "test2" {
			t.Error("Delete() did not remove expense test2")
		}
	}

	// Try to delete non-existent expense
	err = store.Delete("nonexistent")
	if err == nil {
		t.Error("Delete() should return error for non-existent ID")
	}
}

func TestStorage_GetByCategory(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_expenses.json")
	store := New(testFile)

	// Add test expenses
	expenses := []models.Expense{
		{ID: "test1", Amount: 50.00, Category: "Food", Date: time.Now()},
		{ID: "test2", Amount: 25.00, Category: "Transport", Date: time.Now()},
		{ID: "test3", Amount: 30.00, Category: "Food", Date: time.Now()},
	}

	for _, exp := range expenses {
		if err := store.Add(exp); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}

	// Get Food expenses
	foodExpenses, err := store.GetByCategory("Food")
	if err != nil {
		t.Fatalf("GetByCategory() error = %v", err)
	}

	if len(foodExpenses) != 2 {
		t.Errorf("GetByCategory(Food) returned %d expenses, want 2", len(foodExpenses))
	}
}

func TestStorage_GetSummaryByCategory(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_expenses.json")
	store := New(testFile)

	// Add test expenses
	expenses := []models.Expense{
		{ID: "test1", Amount: 50.00, Category: "Food", Date: time.Now()},
		{ID: "test2", Amount: 25.00, Category: "Transport", Date: time.Now()},
		{ID: "test3", Amount: 30.00, Category: "Food", Date: time.Now()},
	}

	for _, exp := range expenses {
		if err := store.Add(exp); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}

	summary, err := store.GetSummaryByCategory()
	if err != nil {
		t.Fatalf("GetSummaryByCategory() error = %v", err)
	}

	if summary["Food"] != 80.00 {
		t.Errorf("GetSummaryByCategory() Food = %.2f, want 80.00", summary["Food"])
	}

	if summary["Transport"] != 25.00 {
		t.Errorf("GetSummaryByCategory() Transport = %.2f, want 25.00", summary["Transport"])
	}
}

func TestStorage_GetCategories(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test_expenses.json")
	store := New(testFile)

	// Add test expenses
	expenses := []models.Expense{
		{ID: "test1", Amount: 50.00, Category: "Food", Date: time.Now()},
		{ID: "test2", Amount: 25.00, Category: "Transport", Date: time.Now()},
		{ID: "test3", Amount: 30.00, Category: "Shopping", Date: time.Now()},
	}

	for _, exp := range expenses {
		if err := store.Add(exp); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
	}

	categories, err := store.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories() error = %v", err)
	}

	if len(categories) != 3 {
		t.Errorf("GetCategories() returned %d categories, want 3", len(categories))
	}

	// Check if all expected categories are present
	catMap := make(map[string]bool)
	for _, cat := range categories {
		catMap[cat] = true
	}

	expected := []string{"Food", "Transport", "Shopping"}
	for _, cat := range expected {
		if !catMap[cat] {
			t.Errorf("GetCategories() missing category %s", cat)
		}
	}
}
