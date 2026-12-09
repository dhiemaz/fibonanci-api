package math

import (
	"reflect"
	"testing"
)

func TestCalculateFibonanci(t *testing.T) {
	testCases := []struct {
		n        int
		expected []int
	}{
		{
			n:        1,
			expected: []int{0},
		},
		{
			n:        2,
			expected: []int{0, 1},
		},
		{
			n:        10,
			expected: []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34},
		},
		{
			n:        0,
			expected: []int{},
		},
		{
			n:        -5,
			expected: []int{},
		},
	}

	for _, tc := range testCases {
		result := CalculateFibonacciWithNumberOfNth(tc.n)
		if !reflect.DeepEqual(result, tc.expected) {
			t.Errorf("CalculateFibonacciWithNumberOfNth(%d) = %v, expected %v", tc.n, result, tc.expected)
		}
	}
}
