package problem0044

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(s string, p string) bool) {
	testCases := []struct {
		s    string
		p    string
		want bool
	}{
		{
			s:    "aa",
			p:    "a",
			want: false,
		},
		{
			s:    "aa",
			p:    "*",
			want: true,
		},
		{
			s:    "cb",
			p:    "?a",
			want: false,
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.s, testCase.p)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestIsMatch(t *testing.T) {
	test(t, isMatch)
}
