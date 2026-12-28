// LeetCode Problem 2086: Minimum Number of Food Buckets to Feed the Hamsters
// Difficulty: Medium
// Link: https://leetcode.com/problems/minimum-number-of-food-buckets-to-feed-the-hamsters/
// Approach: Prefer a bucket on the right so it can feed the next hamster too.
// Time Complexity: O(n)
// Space Complexity: O(1)

package minimumnumberoffoodbucketstofeedthehamsters

func minimumBuckets(hamsters string) int {
	count := 0
	for i := 0; i < len(hamsters); i++ {
		if hamsters[i] != 'H' {
			continue
		}
		if i+1 < len(hamsters) && hamsters[i+1] == '.' {
			i += 2
		} else if i == 0 || hamsters[i-1] != '.' {
			return -1
		}
		count++
	}
	return count
}
