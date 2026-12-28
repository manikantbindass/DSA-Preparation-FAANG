// LeetCode Problem 2104: Sum of Subarray Ranges
// Difficulty: Medium
// Link: https://leetcode.com/problems/sum-of-subarray-ranges/
// Approach: Use monotonic stacks to count each value as a subarray maximum or minimum.
// Time Complexity: O(n)
// Space Complexity: O(n)

package sumofsubarrayranges

func subArrayRanges(nums []int) int64 {
	contribution := func(maximum bool) int64 {
		stack := make([]int, 0, len(nums))
		var total int64
		for right := 0; right <= len(nums); right++ {
			for len(stack) > 0 {
				i := stack[len(stack)-1]
				if right < len(nums) {
					// Leave equal values on the stack so the leftmost tie owns the range.
					if maximum && nums[i] >= nums[right] || !maximum && nums[i] <= nums[right] {
						break
					}
				}
				stack = stack[:len(stack)-1]
				left := -1
				if len(stack) > 0 {
					left = stack[len(stack)-1]
				}
				total += int64(nums[i]) * int64(i-left) * int64(right-i)
			}
			if right < len(nums) {
				stack = append(stack, right)
			}
		}
		return total
	}
	return contribution(true) - contribution(false)
}
