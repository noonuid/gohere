package problem0140

import "strings"

func wordBreak(s string, wordDict []string) []string {
	type trieNode struct {
		children [26]*trieNode
		end      bool
	}
	root := &trieNode{}
	for _, word := range wordDict {
		node := root
		for i := 0; i < len(word); i++ {
			idx := word[i] - 'a'
			if node.children[idx] == nil {
				node.children[idx] = &trieNode{}
			}
			node = node.children[idx]
		}
		node.end = true
	}

	n := len(s)
	path := make([]byte, 0, 2*n-1)
	ans := []string{}
	var fn func(cur int, node *trieNode)
	fn = func(cur int, node *trieNode) {
		if cur == n {
			return
		}
		child := node.children[s[cur]-'a']
		if child == nil {
			return
		}
		path = append(path, s[cur])
		if child.end {
			if cur == n-1 {
				ans = append(ans, string(path))
			} else {
				path = append(path, ' ')
				fn(cur+1, root)
				path = path[:len(path)-1]
			}
		}
		fn(cur+1, child)
		path = path[:len(path)-1]
	}

	fn(0, root)
	return ans
}

func wordBreak_memoization(s string, wordDict []string) []string {
	wordMap := map[string]struct{}{}
	for _, word := range wordDict {
		wordMap[word] = struct{}{}
	}

	n := len(s)
	dp := make([][][]string, n)
	var backtrack func(bgn int) [][]string
	backtrack = func(bgn int) [][]string {
		if dp[bgn] != nil {
			return dp[bgn]
		}

		wordsList := [][]string{}
		for end := bgn + 1; end < n; end++ {
			word := s[bgn:end]
			if _, ok := wordMap[word]; ok {
				for _, nextWords := range backtrack(end) {
					wordsList = append(wordsList, append([]string{word}, nextWords...))
				}
			}
		}
		word := s[bgn:]
		if _, ok := wordMap[word]; ok {
			wordsList = append(wordsList, []string{word})
		}
		dp[bgn] = wordsList
		return wordsList
	}

	ans := []string{}
	for _, words := range backtrack(0) {
		ans = append(ans, strings.Join(words, " "))
	}
	return ans
}
