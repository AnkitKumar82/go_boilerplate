package main

import (
	"strings"
	"testing"
)

func TestNormalizePort(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		// Valid inputs
		{
			name:     "empty port defaults to 8080",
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
			input:    ":8080",
			expected: ":8080",
			hasError: false,
		},
		{
			name:     "port with different number",
			input:    "9090",
			expected: ":9090",
			hasError: false,
		},
		{
			name:     "port with colon and different number",
			input:    ":9090",
			expected: ":9090",
			hasError: false,
		},
		{
			name:     "lower bound port",
			input:    "1",
			expected: ":1",
			hasError: false,
		},
		{
			name:     "upper bound port",
			input:    "65535",
			expected: ":65535",
			hasError: false,
		},
		// Invalid inputs
		{
			name:     "zero port",
			input:    "0",
			expected: "",
			hasError: true,
		},
		{
			name:     "port above valid range",
			input:    "65536",
			expected: "",
			hasError: true,
		},
		{
			name:     "negative port",
			input:    "-1",
			expected: "",
			hasError: true,
		},
		{
			name:     "non-numeric port",
			input:    "abc",
			expected: "",
			hasError: true,
		},
		{
			name:     "colon followed by non-numeric port",
			input:    ":abc",
			expected: "",
			hasError: true,
		},
		{
			name:     "colon only",
			input:    ":",
			expected: "",
			hasError: true,
		},
		{
			name:     "digits followed by letters",
			input:    "80abc",
			expected: "",
			hasError: true,
		},
		{
			name:     "two colon-separated numbers",
			input:    "80:90",
			expected: "",
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := normalizePort(tt.input)

			if tt.hasError {
				if err == nil {
					t.Errorf("normalizePort(%q): expected error but got none", tt.input)
				} else {
					// The error message must provide useful information about
					// why the input is invalid (it should mention the input).
					if !strings.Contains(err.Error(), tt.input) {
						t.Errorf("normalizePort(%q): error message %q does not mention the invalid input", tt.input, err.Error())
					}
				}
				// Invalid input must yield an empty normalized value.
				if result != "" {
					t.Errorf("normalizePort(%q): expected empty result on error, got %q", tt.input, result)
				}
			} else {
				if err != nil {
					t.Errorf("normalizePort(%q): unexpected error: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("normalizePort(%q): expected %q, got %q", tt.input, tt.expected, result)
				}
			}
		})
	}
}