package utils

import (
	"testing"
)

func TestGenerateID(t *testing.T) {
	// Generate multiple IDs
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := GenerateID()

		// Check that ID is not empty
		if id == "" {
			t.Error("GenerateID() returned empty string")
		}

		// Check for uniqueness
		if ids[id] {
			t.Errorf("GenerateID() generated duplicate ID: %s", id)
		}
		ids[id] = true
	}

	// Verify we generated 100 unique IDs
	if len(ids) != 100 {
		t.Errorf("GenerateID() generated %d unique IDs, want 100", len(ids))
	}
}

func TestGenerateID_Length(t *testing.T) {
	id := GenerateID()

	// The ID should be hex-encoded 4 bytes = 8 characters
	if len(id) != 8 {
		t.Errorf("GenerateID() length = %d, want 8", len(id))
	}
}

func TestGenerateID_HexFormat(t *testing.T) {
	id := GenerateID()

	// Check if ID contains only hex characters
	for _, c := range id {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("GenerateID() = %s, contains non-hex character: %c", id, c)
		}
	}
}
