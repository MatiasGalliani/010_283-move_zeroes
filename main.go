package main

import (
	"fmt"
)

func moveZeroes(nums []int) []int {
	n := len(nums)

	numZeroes := 0
	for i := range n {
		if nums[i] == 0 {
			numZeroes++
		}
	}

	ans := make([]int, 0, n)
	for i := range n {
		if nums[i] != 0 {
			ans = append(ans, nums[i])
		}
	}

	for numZeroes > 0 {
		ans = append(ans, 0)
		numZeroes--
	}

	for i := range n {
		nums[i] = ans[i]
	}

	return nums
}

func main() {
	nums := []int{0, 1, 0, 3, 12}
	fmt.Println(moveZeroes(nums))
}
