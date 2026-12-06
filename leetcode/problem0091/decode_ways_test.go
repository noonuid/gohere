package problem0091

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(s string) int) {
	testCases := []struct {
		s    string
		want int
	}{
		{
			s:    "12",
			want: 2,
		},
		{
			s:    "226",
			want: 3,
		},
		{
			s:    "06",
			want: 0,
		},
		{
			s:    "2611055971756562",
			want: 4,
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.s)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestNumDecodings(t *testing.T) {
	test(t, numDecodings)
}
