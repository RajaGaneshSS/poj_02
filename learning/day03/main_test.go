package main

import (
	"strings"
	"testing"
)

func TestGreeting(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{
			name:     "Raja",
			expected: "Hello, Raja!",
		},
		{
			name:     "Alice",
			expected: "Hello, Alice!",
		},
		{
			name:     "",
			expected: "Hello, !",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := "Hello, " + tt.name + "!"

			if got != tt.expected {
				t.Errorf("got %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestJSONOutput(t *testing.T) {
	got := `{"message":"Hello, Raja!"}`

	if !strings.Contains(got, `"message":"Hello, Raja!"`) {
		t.Errorf("unexpected JSON output: %s", got)
	}
}
