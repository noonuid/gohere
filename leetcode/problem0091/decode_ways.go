package problem0091

func numDecodings(s string) int {
	n := len(s)
	f := make([]int, n+1)
	f[0] = 1
	if s[0] != '0' {
		f[1] = 1
	} else {
		return 0
	}

	for i := 2; i <= n; i++ {
		if s[i-1] != '0' {
			f[i] += f[i-1]
		}
		if s[i-2] == '1' || (s[i-2] == '2' && s[i-1] <= '6') {
			f[i] += f[i-2]
		}
		if f[i] == 0 {
			return 0
		}
	}

	return f[n]
}
