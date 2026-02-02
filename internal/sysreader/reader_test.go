package sysreader

import (
	"testing"
)

// TestParseRangeList tests the ParseRangeList function with various inputs
func TestParseRangeList(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected []int
	}{
		{
			name:     "Single value",
			input:    "0",
			expected: []int{0},
		},
		{
			name:     "Multiple single values",
			input:    "0,1,2,3",
			expected: []int{0, 1, 2, 3},
		},
		{
			name:     "Range",
			input:    "0-3",
			expected: []int{0, 1, 2, 3},
		},
		{
			name:     "Multiple ranges",
			input:    "0-3,8-11",
			expected: []int{0, 1, 2, 3, 8, 9, 10, 11},
		},
		{
			name:     "Mixed ranges and single values",
			input:    "0-2,5,8-10",
			expected: []int{0, 1, 2, 5, 8, 9, 10},
		},
		{
			name:     "Empty string",
			input:    "",
			expected: []int{},
		},
		{
			name:     "With spaces",
			input:    "0 - 3 , 8 - 11",
			expected: []int{0, 1, 2, 3, 8, 9, 10, 11},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ParseRangeList(tc.input)
			if err != nil {
				t.Fatalf("ParseRangeList(%q) returned error: %v", tc.input, err)
			}

			if len(result) != len(tc.expected) {
				t.Errorf("ParseRangeList(%q) returned %d values, expected %d", tc.input, len(result), len(tc.expected))
				return
			}

			for i, v := range result {
				if v != tc.expected[i] {
					t.Errorf("ParseRangeList(%q)[%d] = %d, expected %d", tc.input, i, v, tc.expected[i])
				}
			}
		})
	}
}

// TestParseRangeListInvalidInput tests ParseRangeList with invalid inputs
func TestParseRangeListInvalidInput(t *testing.T) {
	invalidInputs := []string{
		"abc",
		"0-",
		"-3",
		"0-3-5",
		"a-b",
	}

	for _, input := range invalidInputs {
		t.Run(input, func(t *testing.T) {
			result, err := ParseRangeList(input)
			// ParseRangeList doesn't return errors, it just skips invalid parts
			// So we just verify it doesn't panic and returns something
			if result == nil {
				t.Errorf("ParseRangeList(%q) returned nil", input)
			}
			if err != nil {
				t.Errorf("ParseRangeList(%q) returned error: %v", input, err)
			}
		})
	}
}
