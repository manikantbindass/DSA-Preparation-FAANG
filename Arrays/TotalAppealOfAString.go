// LeetCode Problem 2262: Total Appeal of A String
// Difficulty: Hard
// Link: https://leetcode.com/problems/total-appeal-of-a-string/
// Approach: Count substrings in which each occurrence is the first copy of its letter.
// Time Complexity: O(n)
// Space Complexity: O(1)

package totalappealofastring

func appealSum(s string) int64 {
	var afterLast [26]int
	var total int64
	for i, c := range s {
		letter := c - 'a'
		total += int64(i+1-afterLast[letter]) * int64(len(s)-i)
		afterLast[letter] = i + 1
	}
	return total
}
