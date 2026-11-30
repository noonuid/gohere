package problem0043

import (
	"strconv"
	"strings"
)

func multiply(num1 string, num2 string) string {
	if num1 == "0" || num2 == "0" {
		return "0"
	}
	add := func(num1, num2 string) string {
		m, n := len(num1), len(num2)
		ans := ""
		carry := 0
		for i, j := m-1, n-1; i > -1 || j > -1 || carry > 0; i, j = i-1, j-1 {
			x, y := 0, 0
			if i > -1 {
				x = int(num1[i] - '0')
			}
			if j > -1 {
				y = int(num2[j] - '0')
			}
			sum := x + y + carry
			ans = strconv.Itoa(sum%10) + ans
			carry = sum / 10
		}
		return ans
	}
	m, n := len(num1), len(num2)
	ans := "0"
	for i := n - 1; i > -1; i-- {
		y := int(num2[i] - '0')
		carry := 0
		cur := ""
		for j := n - 1; j > i; j-- {
			cur += "0"
		}
		for j := m - 1; j > -1; j-- {
			x := int(num1[j] - '0')
			product := x*y + carry
			cur = strconv.Itoa(product%10) + cur
			carry = product / 10
		}
		if carry > 0 {
			cur = strconv.Itoa(carry) + cur
		}
		ans = add(ans, cur)
	}
	return ans
}

func multiply_multiplication(num1 string, num2 string) string {
	if num1 == "0" || num2 == "0" {
		return "0"
	}
	m, n := len(num1), len(num2)
	ansArr := make([]int, m+n)
	for i := m - 1; i > -1; i-- {
		x := int(num1[i] - '0')
		for j := n - 1; j > -1; j-- {
			y := int(num2[j] - '0')
			ansArr[i+j+1] += x * y
		}
	}
	for i := m + n - 1; i > 0; i-- {
		ansArr[i-1], ansArr[i] = ansArr[i-1]+ansArr[i]/10, ansArr[i]%10
	}
	var ans strings.Builder
	idx := 0
	if ansArr[0] == 0 {
		idx = 1
	}
	for idx < len(ansArr) {
		ans.WriteString(strconv.Itoa(ansArr[idx]))
		idx++
	}
	return ans.String()
}
