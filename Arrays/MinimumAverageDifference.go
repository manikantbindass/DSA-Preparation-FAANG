// LeetCode Problem 2256: Minimum Average Difference
// Difficulty: Medium
// Link: https://leetcode.com/problems/minimum-average-difference/
// Approach: Track the running prefix and remaining sum, keeping the earliest tie.
// Time Complexity: O(n)
// Space Complexity: O(1)

package minimumaveragedifference

func minimumAverageDifference(nums []int) int {
	var left, right int64
	for _, x := range nums {
		right += int64(x)
	}
	best, index := int64(1<<63-1), 0
	for i, x := range nums {
		left += int64(x)
		right -= int64(x)
		diff := left / int64(i+1)
		if remaining := len(nums) - i - 1; remaining > 0 {
			diff -= right / int64(remaining)
		}
		if diff < 0 {
			diff = -diff
		}
		if diff < best {
			best, index = diff, i
		}
	}
	return index
}
