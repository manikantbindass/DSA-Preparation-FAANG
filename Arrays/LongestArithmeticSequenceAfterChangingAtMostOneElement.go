// LeetCode Problem 3872: Longest Arithmetic Sequence After Changing At Most One Element
// Difficulty: Medium
// Link: https://leetcode.com/problems/longest-arithmetic-sequence-after-changing-at-most-one-element/
// Approach: Extend an arithmetic run at one end or bridge two runs with an integer midpoint.
// Time Complexity: O(n)
// Space Complexity: O(n)

package longestarithmeticsequenceafterchangingatmostoneelement

func longestArithmetic(nums []int) int {
	n := len(nums)
	if n <= 3 {
		return n
	}
	left, right := make([]int, n), make([]int, n)
	left[0], right[n-1] = 1, 1
	for i := 1; i < n; i++ {
		left[i] = 2
		if i >= 2 && nums[i]-nums[i-1] == nums[i-1]-nums[i-2] {
			left[i] = left[i-1] + 1
		}
	}
	for i := n - 2; i >= 0; i-- {
		right[i] = 2
		if i+2 < n && nums[i+1]-nums[i] == nums[i+2]-nums[i+1] {
			right[i] = right[i+1] + 1
		}
	}
	best := 3
	for i := 0; i < n; i++ {
		best = max(best, min(n, 1+left[i]), min(n, 1+right[i]))
		if i == 0 || i == n-1 {
			continue
		}
		gap := nums[i+1] - nums[i-1]
		if gap%2 != 0 {
			continue
		}
		length := 3
		if i >= 2 && nums[i-1]-nums[i-2] == gap/2 {
			length += left[i-1] - 1
		}
		if i+2 < n && nums[i+2]-nums[i+1] == gap/2 {
			length += right[i+1] - 1
		}
		best = max(best, length)
	}
	return best
}
