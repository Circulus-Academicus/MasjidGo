package validator

import (
	"testing"
)

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		hasErr   bool
	}{
		{"081234567890", "+6281234567890", false},
		{"6281234567890", "+6281234567890", false},
		{"+6281234567890", "+6281234567890", false},
		{"0812-3456-7890", "+6281234567890", false},
		{" 0812 3456 7890 ", "+6281234567890", false},
		{"system", "system", false},
		{"12345", "", true},
		{"invalid-phone", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			res, err := NormalizePhone(tt.input)
			if (err != nil) != tt.hasErr {
				t.Fatalf("NormalizePhone(%s) err = %v, wantErr %v", tt.input, err, tt.hasErr)
			}
			if res != tt.expected {
				t.Fatalf("NormalizePhone(%s) = %s, want %s", tt.input, res, tt.expected)
			}
		})
	}
}
