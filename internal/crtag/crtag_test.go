package crtag

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"abc", "#ABC"},
		{"#abc", "#ABC"},
		{" #A1 ", "#A1"},
		{"", ""},
	}

	for _, tt := range tests {
		actual := Normalize(tt.input)
		if actual != tt.expected {
			t.Errorf("Normalize(%q) = %q, expected %q", tt.input, actual, tt.expected)
		}
	}
}
