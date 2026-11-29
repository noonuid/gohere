package problem0016

import (
	"math"
	"slices"
)

func threeSumClosest(nums []int, target int) int {
	abs := func(num int) int {
		if num < 0 {
			return -num
		}
		return num
	}
	n := len(nums)
	sum := math.MaxInt - abs(target)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				if s := nums[i] + nums[j] + nums[k]; abs(s-target) < abs(sum-target) {
					sum = s
					if sum == 0 {
						return sum
					}
				}
			}
		}
	}
	return sum
}

func threeSumClosest_sort(nums []int, target int) int {
	abs := func(num int) int {
		if num < 0 {
			return -num
		}
		return num
	}
	slices.Sort(nums)
	n := len(nums)
	sum := math.MaxInt - abs(target)
	for i := 0; i < n-2; i++ {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		if s := nums[i] + nums[i+1] + nums[i+2]; s >= target {
			if s-target < abs(sum-target) {
				return s
			}
			break
		}
		if s := nums[i] + nums[n-2] + nums[n-1]; s <= target {
			if target-s < abs(sum-target) {
				sum = s
			}
			continue
		}
		j, k := i+1, n-1
		for j < k {
			if s := nums[i] + nums[j] + nums[k]; s == target {
				return target
			} else {
				if abs(s-target) < abs(sum-target) {
					sum = s
				}

				if s < target {
					j = j + 1
					for j < k && nums[j] == nums[j-1] {
						j++
					}
				} else {
					k = k - 1
					for j < k && nums[k] == nums[k+1] {
						k--
					}
				}
			}
		}
	}
	return sum
}
