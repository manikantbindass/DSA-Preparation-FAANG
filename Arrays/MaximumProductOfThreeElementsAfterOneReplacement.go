// LeetCode Problem 3732: Maximum Product of Three Elements After One Replacement
// Difficulty: Medium
// Link: https://leetcode.com/problems/maximum-product-of-three-elements-after-one-replacement/
// Approach: Keep the two largest magnitudes and choose the replacement sign to match their product.
// Time Complexity: O(n)
// Space Complexity: O(1)

package maximumproductofthreeelementsafteronereplacement

func maxProduct(nums []int) int64 {
	first, second := 0, 0
	for _, x := range nums {
		if x < 0 {
			x = -x
		}
		if x >= first {
			first, second = x, first
		} else if x > second {
			second = x
		}
	}
	return int64(first) * int64(second) * 100_000
}
