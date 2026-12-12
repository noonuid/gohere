package problem0166

import "strconv"

func fractionToDecimal(numerator int, denominator int) string {
	abs := func(num int) int {
		if num < 0 {
			return -num
		}
		return num
	}
	sign := ""
	if numerator*denominator < 0 {
		sign = "-"
	}
	numerator, denominator = abs(numerator), abs(denominator)
	quotient, remainder := numerator/denominator, numerator%denominator
	if remainder == 0 {
		return sign + strconv.Itoa(quotient)
	}
	ans := []byte(sign + strconv.Itoa(quotient) + ".")
	rPos := map[int]int{remainder: len(ans)}
	for remainder != 0 {
		remainder *= 10
		quotient = remainder / denominator
		remainder = remainder % denominator
		ans = append(ans, '0'+byte(quotient))
		if pos, ok := rPos[remainder]; ok {
			return string(ans[:pos]) + "(" + string(ans[pos:]) + ")"
		}
		rPos[remainder] = len(ans)
	}
	return string(ans)
}
