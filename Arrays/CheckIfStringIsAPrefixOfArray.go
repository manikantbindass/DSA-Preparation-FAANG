// LeetCode Problem 1961: Check If String Is a Prefix of Array
// Difficulty: Easy
// Link: https://leetcode.com/problems/check-if-string-is-a-prefix-of-array/
// Approach: Consume whole words and stop only on a word boundary.
// Time Complexity: O(len(s))
// Space Complexity: O(1)

package checkifstringisaprefixofarray

import "strings"

func isPrefixString(s string, words []string) bool {
	for _, word := range words {
		if !strings.HasPrefix(s, word) {
			return false
		}
		s = s[len(word):]
		if len(s) == 0 {
			return true
		}
	}
	return false
}
