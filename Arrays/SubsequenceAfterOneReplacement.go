// LeetCode Problem 3983: Subsequence After One Replacement
// Difficulty: Medium
// Link: https://leetcode.com/problems/subsequence-after-one-replacement/
// Approach: Track the longest matched prefixes with zero or at most one change.
// Time Complexity: O(len(t))
// Space Complexity: O(1)

package subsequenceafteronereplacement

func canMakeSubsequence(s string, t string) bool {
	exact, changed := 0, 0
	for i := 0; i < len(t) && changed < len(s); i++ {
		// Spend the change here or extend a previous match without spending it.
		if s[changed] == t[i] {
			changed++
		}
		changed = max(changed, exact+1)
		if s[exact] == t[i] {
			exact++
		}
	}
	return changed == len(s)
}
