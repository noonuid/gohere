package problem0166

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(numerator int, denominator int) string) {
	testCases := []struct {
		numerator   int
		denominator int
		want        string
	}{
		{
			numerator:   1,
			denominator: 2,
			want:        "0.5",
		},
		{
			numerator:   2,
			denominator: 1,
			want:        "2",
		},
		{
			numerator:   4,
			denominator: 333,
			want:        "0.(012)",
		},
		{
			numerator:   1,
			denominator: -1,
			want:        "-1",
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.numerator, testCase.denominator)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestFractionToDecimal(t *testing.T) {
	test(t, fractionToDecimal)
}
