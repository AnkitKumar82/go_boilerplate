package main

import (
	"testing"
)

func TestNormalizePort(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{
			name:     "empty port",
			input:    "",
			expected: ":8080",
			hasError: false,
		},
		{
			name:     "port without colon",
			input:    "8080",
			expected: ":8080",
			hasError: false,
		},
		{
			name:     "port with colon",
			input:    ":9090",
			expected: ":9090",
			hasError: false,
		},
		{
			name:     "port with different number",
			input:    "3000",
			expected: ":3000",
			hasError: false,
		},
		{
			name:     "port with colon and different number",
			input:    ":5000",
			expected: ":5000",
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := normalizePort(tt.input)
			
			if tt.hasError && err == nil {
				t.Errorf("Expected error but got none")
			}
			
			if !tt.hasError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}