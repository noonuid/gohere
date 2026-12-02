package problem0029

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(dividend int, divisor int) int) {
	testCases := []struct {
		dividend int
		divisor  int
		want     int
	}{
		{
			dividend: 10,
			divisor:  3,
			want:     3,
		},
		{
			dividend: 7,
			divisor:  -3,
			want:     -2,
		},
		{
			dividend: -2147483648,
			divisor:  -1,
			want:     2147483647,
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.dividend, testCase.divisor)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestDivide(t *testing.T) {
	test(t, divide)
}

func TestDivide_subtraction(t *testing.T) {
	test(t, divide_subtraction)
}
