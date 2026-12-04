package problem0038

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(n int) string) {
	testCases := []struct {
		n    int
		want string
	}{
		{
			n:    4,
			want: "1211",
		},
		{
			n:    1,
			want: "1",
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.n)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestCountAndSay(t *testing.T) {
	test(t, countAndSay)
}

func TestCountAndSay_iteration(t *testing.T) {
	test(t, countAndSay_iteration)
}
