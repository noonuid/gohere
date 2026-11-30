package problem0043

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(num1 string, num2 string) string) {
	testCases := []struct {
		num1 string
		num2 string
		want string
	}{
		{
			num1: "2",
			num2: "3",
			want: "6",
		},
		{
			num1: "123",
			num2: "456",
			want: "56088",
		},
		{
			num1: "9133",
			num2: "0",
			want: "0",
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.num1, testCase.num2)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestMultiply(t *testing.T) {
	test(t, multiply)
}

func TestMultiply_multiplication(t *testing.T) {
	test(t, multiply_multiplication)
}
