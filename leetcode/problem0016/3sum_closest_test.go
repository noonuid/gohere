package problem0016

import (
	"reflect"
	"testing"
)

func test(t *testing.T, fn func(nums []int, target int) int) {
	testCases := []struct {
		nums   []int
		target int
		want   int
	}{
		{
			nums:   []int{-1, 2, 1, -4},
			target: 1,
			want:   2,
		},
		{
			nums:   []int{0, 0, 0},
			target: 1,
			want:   0,
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.nums, testCase.target)

		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestThreeSumClosest(t *testing.T) {
	test(t, threeSumClosest)
}

func TestThreeSumClosest_sort(t *testing.T) {
	test(t, threeSumClosest_sort)
}
