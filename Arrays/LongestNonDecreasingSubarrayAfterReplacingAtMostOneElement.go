// LeetCode Problem 3738: Longest Non-Decreasing Subarray After Replacing at Most One Element
// Difficulty: Medium
// Link: https://leetcode.com/problems/longest-non-decreasing-subarray-after-replacing-at-most-one-element/
// Approach: Join adjacent non-decreasing runs if their boundary values allow a replacement.
// Time Complexity: O(n)
// Space Complexity: O(n)

package longestnondecreasingsubarrayafterreplacingatmostoneelement

func longestSubarray(nums []int) int {
	n := len(nums)
	right := make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		right[i] = 1
		if i+1 < n && nums[i] <= nums[i+1] {
			right[i] += right[i+1]
		}
	}
	best, left := 0, 0
	for i, x := range nums {
		best = max(best, 1+left, 1+right[i+1])
		if i > 0 && i+1 < n && nums[i-1] <= nums[i+1] {
			best = max(best, left+1+right[i+1])
		}
		if i > 0 && nums[i-1] > x {
			left = 0
		}
		left++
	}
	return best
}
