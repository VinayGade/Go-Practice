package practice

import (
	"testing"
)

// Balanced Splits of a Binary String

/*
Given binary string s .
find the maximum number of substrings it can be split into
such that all substrings have equal number of 0s and 1s.

 If it is not possible to split s satisfying the conditions then return -1.

 Input: s = "0100110101"
Output: 4
Explanation:
The required substrings are 01, 0011, 01 and 01.

Input: s = "0111100010"
Output: 3

Input: s = "0010"
Output: -1
* */
// approach 1: Greedy approach

func countBalancedSplits(s string) int {
	balance := 0
	ans := 0

	for i := 0; i < len(s); i++ {
		if s[i] == '0' {
			balance++
		} else {
			balance--
		}

		// As soon as balance hits 0, increment the split count
		if balance == 0 {
			ans++
		}
	}

	// If balance isn't 0 at the end, equal split is impossible
	if balance != 0 {
		return -1
	}

	return ans
}

// approach 2: Stack-based approach

func maxSubStrStack(s string) int {
	var stack []byte
	ans := 0

	for i := 0; i < len(s); i++ {
		char := s[i]

		// If stack is non-empty and top element is different from current char, pop
		if len(stack) > 0 && stack[len(stack)-1] != char {
			stack = stack[:len(stack)-1] // Pop top element
		} else {
			stack = append(stack, char) // Push current char
		}

		// An empty stack signifies a balanced substring split point
		if len(stack) == 0 {
			ans++
		}
	}

	// Unmatched elements remain in the stack
	if len(stack) > 0 {
		return -1
	}

	return ans
}

func TestMaxSubStr(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		// Standard Problem Examples
		{
			name:     "Sample Case 1 - Multiple splits",
			input:    "0100110101",
			expected: 4, // "01", "0011", "01", "01"
		},
		{
			name:     "Sample Case 2 - Larger nested balanced blocks",
			input:    "0111100010",
			expected: 3, // "01", "111000", "10"
		},
		{
			name:     "Sample Case 3 - Unequal count (Impossible)",
			input:    "0010",
			expected: -1,
		},

		// Edge Cases
		{
			name:     "Minimal valid balanced string",
			input:    "01",
			expected: 1,
		},
		{
			name:     "Single character (Impossible)",
			input:    "0",
			expected: -1,
		},
		{
			name:     "Empty string",
			input:    "",
			expected: 0,
		},
		{
			name:     "All identical characters (Impossible)",
			input:    "00000",
			expected: -1,
		},
		{
			name:     "Alternating pattern",
			input:    "01010101",
			expected: 4, // "01", "01", "01", "01"
		},
		{
			name:     "Large single balanced block",
			input:    "00001111",
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run("Greedy_"+tt.name, func(t *testing.T) {
			got := countBalancedSplits(tt.input)
			if got != tt.expected {
				t.Errorf("countBalancedSplits(%q) = %d; want %d", tt.input, got, tt.expected)
			}
		})

		t.Run("Stack_"+tt.name, func(t *testing.T) {
			got := maxSubStrStack(tt.input)
			if got != tt.expected {
				t.Errorf("maxSubStrStack(%q) = %d; want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func BenchmarkGreedy(b *testing.B) {
	input := "01001101010111100010"
	for i := 0; i < b.N; i++ {
		countBalancedSplits(input)
	}
}

func BenchmarkStack(b *testing.B) {
	input := "01001101010111100010"
	for i := 0; i < b.N; i++ {
		maxSubStrStack(input)
	}
}
