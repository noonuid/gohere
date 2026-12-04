package problem0038

import (
	"strconv"
	"strings"
)

func countAndSay(n int) string {
	if n == 1 {
		return "1"
	}
	pre := countAndSay(n - 1)
	var ans strings.Builder
	for i := 0; i < len(pre); {
		j := i + 1
		for j < len(pre) && pre[j] == pre[i] {
			j++
		}
		ans.WriteString(strconv.Itoa(j - i))
		ans.WriteByte(pre[i])
		i = j
	}
	return ans.String()
}

func countAndSay_iteration(n int) string {
	pre := "1"
	for num := 2; num <= n; num++ {
		var cur strings.Builder
		for bgn, i := 0, 0; i < len(pre); bgn = i {
			for i < len(pre) && pre[i] == pre[bgn] {
				i++
			}
			cur.WriteString(strconv.Itoa(i - bgn))
			cur.WriteByte(pre[bgn])
		}
		pre = cur.String()
	}
	return pre
}
