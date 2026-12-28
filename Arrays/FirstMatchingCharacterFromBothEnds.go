// LeetCode Problem 3884: First Matching Character From Both Ends
// Difficulty: Easy
// Link: https://leetcode.com/problems/first-matching-character-from-both-ends/
// Approach: Compare mirrored positions through the center.
// Time Complexity: O(n)
// Space Complexity: O(1)

package firstmatchingcharacterfrombothends

func firstMatchingIndex(s string) int {
	for i := 0; i < len(s)-i; i++ {
		if s[i] == s[len(s)-1-i] {
			return i
		}
	}
	return -1
}
