package random

import (
	"strings"
	"testing"
)

func TestNewRandomString(t *testing.T) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	tests := []struct {
		name   string
		length int
	}{
		{name: "length 6", length: 6},
		{name: "length 10", length: 10},
		{name: "length 15", length: 15},
		{name: "length 0", length: 0},
		{name: "length 1", length: 1},
		{name: "length 100", length: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewRandomString(tt.length)

			// Check length
			if len(got) != tt.length {
				t.Errorf("NewRandomString(%d) length = %d, want %d", tt.length, len(got), tt.length)
			}

			// Check that all characters are from the charset
			for _, char := range got {
				if !strings.ContainsRune(charset, char) {
					t.Errorf("NewRandomString(%d) contains invalid character: %c", tt.length, char)
				}
			}
		})
	}
}

func TestNewRandomString_Randomness(t *testing.T) {
	// Test that multiple calls produce different strings (with high probability)
	const length = 20
	const iterations = 100

	results := make(map[string]bool)
	for i := 0; i < iterations; i++ {
		result := NewRandomString(length)
		if results[result] {
			t.Errorf("NewRandomString(%d) produced duplicate result: %s", length, result)
		}
		results[result] = true
	}

	// With 100 iterations of length 20, we should get mostly unique strings
	// Allow some tolerance for collisions (very unlikely but possible)
	if len(results) < iterations*9/10 {
		t.Errorf("NewRandomString(%d) produced too many duplicates: %d unique out of %d", length, len(results), iterations)
	}
}

func TestNewRandomString_EdgeCases(t *testing.T) {
	t.Run("zero length", func(t *testing.T) {
		result := NewRandomString(0)
		if result != "" {
			t.Errorf("NewRandomString(0) = %q, want empty string", result)
		}
	})

	t.Run("negative length", func(t *testing.T) {
		result := NewRandomString(-1)
		if len(result) != 0 {
			t.Errorf("NewRandomString(-1) should return empty string, got length %d", len(result))
		}
	})
}
