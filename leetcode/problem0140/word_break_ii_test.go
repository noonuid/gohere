package problem0140

import (
	"reflect"
	"slices"
	"testing"
)

func test(t *testing.T, fn func(s string, wordDict []string) []string) {
	testCases := []struct {
		s        string
		wordDict []string
		want     []string
	}{
		{
			s:        "catsanddog",
			wordDict: []string{"cat", "cats", "and", "sand", "dog"},
			want: []string{
				"cats and dog",
				"cat sand dog",
			},
		},
		{
			s:        "pineapplepenapple",
			wordDict: []string{"apple", "pen", "applepen", "pine", "pineapple"},
			want: []string{
				"pine apple pen apple",
				"pineapple pen apple",
				"pine applepen apple",
			},
		},
	}

	for caseIndex, testCase := range testCases {
		got := fn(testCase.s, testCase.wordDict)

		slices.Sort(testCase.want)
		slices.Sort(got)
		if !reflect.DeepEqual(testCase.want, got) {
			t.Errorf("\ncase index: %d\nwant: %v\ngot : %v",
				caseIndex, testCase.want, got)
		}
	}
}

func TestWordBreak(t *testing.T) {
	test(t, wordBreak)
}

func TestWordBreak_memoization(t *testing.T) {
	test(t, wordBreak_memoization)
}
