package problem0029

import "math"

func divide(dividend int, divisor int) int {
	if dividend == math.MinInt32 {
		if divisor == 1 {
			return math.MinInt32
		}
		if divisor == -1 {
			return math.MaxInt32
		}
	} else if dividend == 0 {
		return 0
	}
	if divisor == math.MinInt32 {
		if dividend == math.MinInt32 {
			return 1
		}
		return 0
	}

	// productAtLeastDividend 判断在负数语境下是否满足 negDivisor * quotient >= negDividend。
	// negDividend 和 negDivisor 均为负数，quotient 为非负的待尝试商值。
	// 返回 true 表示当前商不会让乘积超过被除数；返回 false 表示乘积已超过被除数（负数意义上更小）。
	productAtLeastDividend := func(negDividend, negDivisor, quotient int) bool {
		// product 在当前二进制位为 1 时累加当前二进制位对应的“negDivisor * (2^k)”（负数）。
		// weight 表示当前位权对应的除数倍增结果：negDivisor * (2^k)（负数）。
		for product, weight := 0, negDivisor; quotient > 0; quotient >>= 1 {
			// 若最低二进制位为 1，则需要将当前位对应的负数乘积累加进总乘积。
			if quotient&1 == 1 {
				// 在负数下，等价判断 product + negDividend < negDividend，改写为减法防止溢出。
				if product < negDividend-weight {
					return false
				}
				product += weight
			}
			// 还有更高二进制位时，将当前权重翻倍。
			if quotient > 1 {
				// 等价判断 weight + weight < negDividend，改写为减法防止溢出。
				if weight < negDividend-weight {
					return false
				}
				weight += weight
			}
		}
		return true
	}

	neg := false
	if dividend > 0 {
		dividend = -dividend
		neg = !neg
	}
	if divisor > 0 {
		divisor = -divisor
		neg = !neg
	}

	ans := 0
	left, right := 1, math.MaxInt32
	for left <= right {
		mid := left + (right-left)>>1
		if productAtLeastDividend(dividend, divisor, mid) {
			ans = mid
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	if neg {
		return -ans
	}
	return ans
}

func divide_subtraction(dividend int, divisor int) int {
	if dividend == math.MinInt32 {
		if divisor == 1 {
			return math.MinInt32
		}
		if divisor == -1 {
			return math.MaxInt32
		}
	}
	if divisor == math.MinInt32 {
		if dividend == math.MinInt32 {
			return 1
		}
		return 0
	}

	neg := false
	if dividend > 0 {
		dividend = -dividend
		neg = !neg
	}
	if divisor > 0 {
		divisor = -divisor
		neg = !neg
	}
	ans := 0
	for dividend <= divisor {
		multiDivisor := divisor
		weight := 1
		dividend -= multiDivisor
		ans += weight
		for dividend-multiDivisor <= multiDivisor {
			multiDivisor += multiDivisor
			weight += weight
			dividend -= multiDivisor
			ans += weight
		}
	}
	if neg {
		return -ans
	}
	return ans
}
