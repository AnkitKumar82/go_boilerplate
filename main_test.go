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
		wantErr  string
	}{
		{"empty port", "", ":8080", ""},
		{"default port", "8080", ":8080", ""},
		{"default with colon", ":8080", ":8080", ""},
		{"without colon", "9090", ":9090", ""},
		{"with colon", ":9090", ":9090", ""},
		{"different number", "3000", ":3000", ""},
		{"different number with colon", ":5000", ":5000", ""},
		{"minimum", "1", ":1", ""},
		{"maximum", "65535", ":65535", ""},
		{"leading zeros", ":0080", ":0080", ""},
		{"zero", "0", "", "1 and 65535"},
		{"zero with colon", ":0", "", "1 and 65535"},
		{"above maximum", "65536", "", "1 and 65535"},
		{"overflow", "999999999999999999999", "", "1 and 65535"},
		{"negative", "-1", "", "digits"},
		{"plus sign", "+80", "", "digits"},
		{"text", "abc", "", "digits"},
		{"text with colon", ":abc", "", "digits"},
		{"colon only", ":", "", "digits"},
		{"multiple colons", "::80", "", "digits"},
		{"trailing text", "80abc", "", "digits"},
		{"internal colon", "80:90", "", "digits"},
		{"whitespace", " 80", "", "digits"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := normalizePort(tt.input)

			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected an error containing %q, got %v", tt.wantErr, err)
			}

			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}
