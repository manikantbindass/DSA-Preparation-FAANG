// LeetCode Problem 3500: Minimum Cost to Divide Array Into Subarrays
// Difficulty: Hard
// Link: https://leetcode.com/problems/minimum-cost-to-divide-array-into-subarrays/
// Approach: Charge each partition start its k penalty on the entire remaining suffix.
// Time Complexity: O(n^2)
// Space Complexity: O(n)

package minimumcosttodividearrayintosubarrays

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)
	prefix := make([]int64, n+1)
	for i, c := range cost {
		prefix[i+1] = prefix[i] + int64(c)
	}
	dp := make([]int64, n+1)
	var sum int64
	for i, x := range nums {
		sum += int64(x)
		end := i + 1
		dp[end] = 1<<63 - 1
		for start := 0; start < end; start++ {
			segment := sum * (prefix[end] - prefix[start])
			penalty := int64(k) * (prefix[n] - prefix[start])
			dp[end] = min(dp[end], dp[start]+segment+penalty)
		}
	}
	return dp[n]
}
